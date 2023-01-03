package clean

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/cpasneedles/gossandra/structs"
)

// Extrait toutes les pistes de type 'sous-titre' des informations du fichier MKV obtenus via la commande 'mkvinfo'.
// et crée un array contenant les informations de la piste par rapport à la structure 'Track'.
func analyserMkvInfo(mkvInfo string) ([]structs.Track, error) {
	// Array contenant des structures 'Track'.
	var tracks []structs.Track

	scanner := bufio.NewScanner(strings.NewReader(mkvInfo))
	regex := regexp.MustCompile(`^\| \+ Piste$`)
	regexNumero := regexp.MustCompile(`^\|  \+ Numéro de la piste: (\d+)`)
	regexNom := regexp.MustCompile(`^\|  \+ Nom: (.+)$`)
	regexLangue := regexp.MustCompile(`^\|  \+ Langue : (.+)$`)
	regexWidthPixel := regexp.MustCompile(`^\|   \+ Largeur \(pixel\): (\d+)$`)
	regexHeightPixel := regexp.MustCompile(`^\|   \+ Hauteur \(pixel\): (\d+)$`)
	regexType := regexp.MustCompile(`^\|  \+ Type de piste: (.+)$`)

	var track structs.Track

	for scanner.Scan() {
		line := scanner.Text()
		if regex.MatchString(line) {
			if track.ID >= 0 && track.Type != "" {
				tracks = append(tracks, track)
			}
			track = structs.Track{}
		} else if matches := regexNumero.FindStringSubmatch(line); len(matches) == 2 {
			id, err := strconv.Atoi(matches[1])
			if err != nil {
				return []structs.Track{}, err
			}
			track.ID = id - 1
		} else if matches := regexNom.FindStringSubmatch(line); len(matches) == 2 {
			track.Name = matches[1]
		} else if matches := regexLangue.FindStringSubmatch(line); len(matches) == 2 {
			track.Language = matches[1]
		} else if matches := regexType.FindStringSubmatch(line); len(matches) == 2 {
			track.Type = matches[1]
		} else if matches := regexWidthPixel.FindStringSubmatch(line); len(matches) == 2 {
			width, err := strconv.Atoi(matches[1])
			if err != nil {
				return []structs.Track{}, err
			}
			track.WidthPixel = width
		} else if matches := regexHeightPixel.FindStringSubmatch(line); len(matches) == 2 {
			height, err := strconv.Atoi(matches[1])
			if err != nil {
				return []structs.Track{}, err
			}
			track.HeightPixel = height
		}
	}

	if track.ID >= 0 && track.Type != "" {
		tracks = append(tracks, track)
	}

	return tracks, nil
}

// Convertit un fichier ASS au format WebVTT
func convertAssToVtt(input string, output string) error {
	if !strings.HasSuffix(input, "ass") {
		fmt.Println(input)
		return errors.New("error: Ce n'est pas un fichier ASS")
	}

	cmd := exec.Command("ffmpeg", "-i", input, "-c:s", "webvtt", output)

	if err := cmd.Start(); err != nil {
		fmt.Println("TEST-3")
		return err
	}

	if err := cmd.Wait(); err != nil {
		return err
	}

	return nil
}

// Extrait les sous titres du fichier MKV et les convertis au format WebVTT.
func extractTrack(input string, subDirectory string, newRegex regexp.Regexp) ([]structs.Track, error) {
	var inputBase = filepath.Base(input)
	var inputExt = filepath.Ext(inputBase)

	if !newRegex.MatchString(inputBase) || inputExt != ".mkv" {
		return []structs.Track{}, errors.New("error: Ce n'est pas un fichier MKV ou ne correspond pas au regex")
	}

	file, err := extractAnimeDetails(inputBase, &newRegex)
	if err != nil {
		return []structs.Track{}, err
	}

	if _, err := os.Stat(input); os.IsNotExist(err) {
		return []structs.Track{}, err
	}
	defer os.Remove(input)

	// Output des infos du fichier mkv.
	infoMkvFile := strings.TrimSuffix(input, inputExt) + "_info.txt"

	cmd := exec.Command("mkvinfo", input)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return []structs.Track{}, err
	}

	if err := cmd.Start(); err != nil {
		return []structs.Track{}, err
	}

	outputFile, err := os.Create(infoMkvFile)
	if err != nil {
		return []structs.Track{}, err
	}

	// Copier la sortie de la commande vers le fichier de sortie.
	_, err = io.Copy(outputFile, stdout)
	if err != nil {
		return []structs.Track{}, err
	}

	// Attendre la fin de la commande.
	err = cmd.Wait()
	if err != nil {
		return []structs.Track{}, err
	}

	info, err := os.Open(infoMkvFile)
	if err != nil {
		return []structs.Track{}, err
	}

	scanner := bufio.NewScanner(info)
	var mkvInfoString string
	for scanner.Scan() {
		mkvInfoString += scanner.Text() + "\n"
	}

	outputFile.Close()
	info.Close()
	defer os.Remove(infoMkvFile)

	tracks, err := analyserMkvInfo(mkvInfoString)
	if err != nil {
		return []structs.Track{}, nil
	}

	for _, track := range tracks {
		var outputExtractFile string
		var ext string
		if track.Type == "sous-titres" {
			ext = "vtt"
		} else if track.Type == "audio" {
			ext = "aac"
		}

		outputExtractFile = ""
		if track.Name != "" {
			outputExtractFile = fmt.Sprintf("%d_%s", file.Episode, track.Name)
		}
		if track.Language != "" {
			if outputExtractFile == "" {
				outputExtractFile = fmt.Sprintf("%d_%s", file.Episode, track.Language)
			} else {
				outputExtractFile += fmt.Sprintf("_%s", track.Language)
			}
		}
		if outputExtractFile != "" {
			outputExtractFile += fmt.Sprintf(".%s", ext)
			outputExtractFile = filepath.Join(subDirectory, outputExtractFile)
		}

		if track.Type == "vidéo" {
			outputExtractFile = filepath.Join(subDirectory, fmt.Sprintf("%d_%dx%d.%s", file.Episode, track.WidthPixel, track.HeightPixel, "mp4"))
		}

		outputExtractFile = strings.ReplaceAll(outputExtractFile, " ", "-")

		if _, err := os.Stat(outputExtractFile); os.IsNotExist(err) {
			if track.Type == "sous-titres" {
				outputExtractFile = strings.Trim(outputExtractFile, filepath.Ext(outputExtractFile)) + ".ass"
			}
			// Extraire tous les pistes du fichier MKV
			cmd := exec.Command("mkvextract", "tracks", input, strconv.Itoa(track.ID)+":"+outputExtractFile)
			if track.Type == "vidéo" {
				cmd = exec.Command("ffmpeg", "-i", input, "-c", "copy", "-map", "0:v:0", outputExtractFile)
			}

			if err := cmd.Start(); err != nil {
				return []structs.Track{}, err
			}

			if err := cmd.Wait(); err != nil {
				return []structs.Track{}, err
			}

			if track.Type == "sous-titres" {
				// Fichier de sortie du sous titre au format WebVTT
				outputSubVtt := strings.TrimSuffix(outputExtractFile, filepath.Ext(outputExtractFile)) + ".vtt"
				if err := convertAssToVtt(outputExtractFile, outputSubVtt); err != nil {
					return []structs.Track{}, err
				}

				// Supprimer le fichier ASS après l'avoir converti au format WebVTT.
				os.Remove(outputExtractFile)
			}
		}
	}

	return tracks, nil
}
