package clean

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/cpasneedles/gossandra/structs"
)

const (
	seasonPrefix    = "season_"
	duplicateFolder = "duplicate"
)

// Compile regular expression to match input string
var regex = *regexp.MustCompile(`^\[CR\] (.*) - S(\d+)E(\d+) \[(\d+)p\](?:\.\d+)?\.(.*)\.(.*)$`)

// Function to get anime details just with filename
func extractAnimeDetails(input string, re *regexp.Regexp) (episode structs.AnimeEpisode, err error) {
	if !re.MatchString(input) {
		return episode, fmt.Errorf("error: Invalid file name %s", input)
	}
	matches := re.FindStringSubmatch(input)
	episode.Name = matches[1]
	episode.Season, _ = strconv.Atoi(matches[2])
	episode.Episode, _ = strconv.Atoi(matches[3])
	episode.Quality = matches[4]
	episode.Language = matches[5]
	episode.Extension = matches[6]
	return episode, nil
}

// This is a function to clean up the directory
func moveFiles(sourceDirectory string) error {
	// Walk through all files in sourceDirectory
	if err := filepath.Walk(sourceDirectory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		} else if info.IsDir() || !regex.MatchString(info.Name()) {
			return nil
		}

		file, err := extractAnimeDetails(info.Name(), &regex)
		if err != nil {
			return err
		}

		// Get directory name
		dirName := filepath.Join(sourceDirectory, strings.Replace(file.Name, " ", "+", -1))

		// Check if directory exists
		if _, err := os.Stat(dirName); os.IsNotExist(err) {
			// Create new directory with name "dirName"
			if err = os.Mkdir(dirName, os.ModePerm); err != nil {
				return err
			}
			//fmt.Println("Directory successfully created")
		}

		seasonDir := filepath.Join(dirName, seasonPrefix+strconv.Itoa(file.Season))
		if _, err := os.Stat(seasonDir); os.IsNotExist(err) {
			// Create new directory with name "dirName"
			if err = os.Mkdir(seasonDir, os.ModePerm); err != nil {
				return err
			}
		}

		// Set new name of file
		var filename string
		if file.Extension == "ass" {
			filename = strings.Replace(strconv.Itoa(file.Season)+"_"+strconv.Itoa(file.Episode)+"_"+file.Language+"."+file.Extension, " ", "+", -1)
		} else {
			filename = strings.Replace(strconv.Itoa(file.Season)+"_"+strconv.Itoa(file.Episode)+"_"+file.Language+"_"+file.Quality+"."+file.Extension, " ", "+", -1)
		}

		dstPath := strings.Replace(filepath.Join(seasonDir, filename), " ", "+", -1)

		// Check if file already exists in destination path directory
		if _, err := os.Stat(dstPath); err == nil {
			dupPath := filepath.Join(seasonDir, duplicateFolder)
			dstDupPath := filepath.Join(dupPath, filename)

			// Check if duplicate path already exists
			if _, err := os.Stat(dupPath); os.IsNotExist(err) {
				// Create new directory with name "dupPath"
				if err = os.Mkdir(dupPath, os.ModePerm); err != nil {
					return err
				}
			}

			// Moov duplicate file to directory
			if err = os.Rename(path, dstDupPath); err != nil {
				return err
			}

			return nil
		}

		// Move file to season directory
		if err = os.Rename(path, dstPath); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

func AnimeCleanFolder(folder string) error {
	// Open directory
	dir, err := os.Open(folder)
	if err != nil {
		return err
	}
	defer dir.Close()

	// Get dir data
	dirStat, err := dir.Stat()
	if err != nil {
		return err
	}

	// Get if dir is valid dir
	if !dirStat.IsDir() {
		return errors.New(dir.Name() + " , This is not a folder.")
	}

	// Move files in her directory
	if err = moveFiles(dir.Name()); err != nil {
		return err
	}

	// Extract subtitles (ASS) from video (MKV)
	// if err = assExtractFromMKV("E:/videos_3/test/oui.mkv"); err != nil {
	// 	return err
	// }

	return nil
}

func assExtractFromMKV(file string) error {
	// Ouvrez le fichier MKV et récupérez les informations sur les pistes de sous-titres
	output, err := exec.Command("ffmpeg", "-i", file).Output()
	fmt.Println("Output: ", string(output))
	if err != nil {
		return err
	}

	// Séparez les lignes de sortie de la commande
	lines := strings.Split(string(output), "\n")

	// Itérez sur les lignes de sortie et récupérez les informations sur les pistes de sous-titres
	for _, line := range lines {
		if strings.Contains(line, "Subtitle") {
			// Récupérez le numéro de piste et le titre du sous-titre
			fields := strings.Fields(line)
			trackNumber := fields[1]
			trackTitle := fields[3]

			// Générez le nom de fichier de sous-titres en utilisant le titre du sous-titre
			subtitlesFilename := trackTitle + ".ass"

			// Utilisez ffmpeg pour extraire la piste de sous-titres du fichier MKV
			cmd := exec.Command("ffmpeg", "-i", file, "-map", "0:s:"+trackNumber, "-c:s", "ass", subtitlesFilename)
			if err = cmd.Run(); err != nil {
				return err
			}
		}
	}

	return nil
}
