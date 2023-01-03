package clean

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/cpasneedles/gossandra/structs"
)

const (
	seasonPrefix    = ""
	duplicateFolder = "duplicate"
)

// Function to get anime details just with filename
func extractAnimeDetails(input string, re *regexp.Regexp) (episode structs.AnimeEpisode, err error) {
	if !re.MatchString(input) {
		return episode, fmt.Errorf("error: Invalid file name %s", input)
	}
	matches := re.FindStringSubmatch(input)

	_, err = strconv.Atoi(matches[1])
	if err != nil {
		episode.Name = matches[1]
		episode.Season, _ = strconv.Atoi(matches[2])
		episode.Episode, _ = strconv.Atoi(matches[3])
	} else {
		episode.Season, _ = strconv.Atoi(matches[1])
		episode.Episode, _ = strconv.Atoi(matches[2])
	}
	episode.Extension = matches[len(matches)-1]
	return episode, nil
}

// Compile regular expression to match input string
var regex = *regexp.MustCompile(`^\[CR\] (.*) - S(\d+)E(\d+) \[(\d+)p\].(.*)$`)
var newRegex = *regexp.MustCompile(`^(\d+)_(\d+).(.*)$`)

//^\[CR\] (.*) - S(\d+)E(\d+) \[(\d+)p\](?:\.\d+)?\.(.*)\.(.*)$

// This is a function to clean up the directory
func moveFiles(sourceDirectory string) error {
	// Walk through all files in sourceDirectory

	dir, err := os.Open(sourceDirectory)
	if err != nil {
		return err
	}
	defer dir.Close()

	// Lire le contenu du dossier
	files, err := dir.Readdir(-1)
	if err != nil {
		return err
	}

	// Parcourir tous les fichiers
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if !regex.MatchString(file.Name()) {
			fmt.Println("Doesn't match with regex:", file)
			continue
		}

		if filepath.Ext(file.Name()) != ".mkv" {
			fmt.Println("Not mkv file:", file)
			continue
		}

		// Obtenir le chemin d'accès complet du fichier
		path, err := filepath.Abs(filepath.Join(sourceDirectory, file.Name()))
		if err != nil {
			return err
		}

		file, err := extractAnimeDetails(file.Name(), &regex)
		if err != nil {
			return err
		}

		// Get directory name
		dirName := filepath.Join(sourceDirectory, strings.ToLower(strings.Replace(file.Name, " ", "-", -1)))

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
		if file.Extension == "mkv" {
			filename = fmt.Sprintf("%d_%d.%s", file.Season, file.Episode, file.Extension)
		}
		filename = strings.Replace(filename, " ", "-", -1)

		dstPath := strings.Replace(filepath.Join(seasonDir, filename), " ", "-", -1)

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

			// Moov duplicate file to duplicate directory
			if err = os.Rename(path, dstDupPath); err != nil {
				return err
			}

			return nil
		}

		// Move file to season directory
		if err = os.Rename(path, dstPath); err != nil {
			return err
		}

		// After rename extract all tracks
		if _, err := extractTrack(dstPath, seasonDir, newRegex); err != nil {
			return err
		}

		//return errors.New("error: Ce n'est pas un fichier MKV ou ne correspond pas au regex")

		return nil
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

	return nil
}
