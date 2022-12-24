package AnimeManager

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/gocql/gocql"
	"github.com/google/uuid"
)

var p = "E:/videos_test"

func CleanF() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	animes, err := getAnimes(p)
	if err != nil {
		panic(err)
	}
	isCreate := createFolder(p, animes)
	log.Println(isCreate)
}

func replaceSpace(value string, time int, all bool) string {
	if all {
		return strings.ReplaceAll(value, " ", "+")
	} else {
		return strings.Replace(value, " ", "+", time)
	}
}

func createFolder(input string, animes []Anime) bool {
	if len(animes) < 1 {
		return false
	} else {
		for key, value := range animes {
			AnimePath := input + "/" + strings.Replace(replaceSpace(value.Title, 0, true), ":", "-", 1)

			animes[key].Path = AnimePath

			if _, err := os.Stat(AnimePath); os.IsNotExist(err) {
				if err := os.MkdirAll(AnimePath, os.ModePerm); err != nil {
					return false
				}
			}

			path, err := os.Open(input)
			if err != nil {
				return false
			}

			defer path.Close()

			f, err := path.Stat()
			if err != nil {
				return false
			}

			if f.IsDir() {
				dirEntry, err := os.ReadDir(path.Name())
				if err != nil {
					return false
				}

				for seasonKey, seasonValue := range value.Seasons {
					SeasonPath := AnimePath + "/" + "s_" + strconv.Itoa(seasonValue.Season_number)

					animes[key].Seasons[seasonKey].Path = SeasonPath

					if _, err := os.Stat(SeasonPath); os.IsNotExist(err) {
						if err := os.MkdirAll(SeasonPath, os.ModePerm); err != nil {
							return false
						}
					}

					for episodeKey, episodeValue := range seasonValue.Episodes {
						if seasonValue.Season_number == episodeValue.Season_number {
							EpisodePath := AnimePath + "/" + "s_" + strconv.Itoa(seasonValue.Season_number) + "/" + "e_" + strconv.Itoa(episodeValue.Episode_number)

							animes[key].Seasons[seasonKey].Episodes[episodeKey].Path = EpisodePath

							if _, err := os.Stat(EpisodePath); os.IsNotExist(err) {
								if err := os.MkdirAll(EpisodePath, os.ModePerm); err != nil {
									return false
								}
							}

							for _, entry := range dirEntry {
								if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".ass") || strings.HasSuffix(entry.Name(), ".mp4") || strings.HasSuffix(entry.Name(), ".mp3") {
									epNum, err := strconv.Atoi(strings.Trim(strings.Split(entry.Name(), "_")[1], "E"))
									if err != nil {
										return false
									}

									if epNum == episodeValue.Episode_number {
										filePath := EpisodePath + "/" + entry.Name()

										if strings.Contains(entry.Name(), replaceSpace(value.Title, 0, true)) {
											if _, err := os.Stat(filePath); os.IsNotExist(err) {
												if err := os.Rename(path.Name()+"/"+entry.Name(), filePath); err != nil {
													return false
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}

		return true
	}
}

func getAnimes(input string) ([]Anime, error) {
	var titles []string
	var anime Anime
	animes := []Anime{}

	path, err := os.Open(input)
	if err != nil {
		return animes, err
	}

	defer path.Close()

	f, err := path.Stat()
	if err != nil {
		return animes, err
	}

	if f.IsDir() {
		dirEntry, err := os.ReadDir(path.Name())
		if err != nil {
			return animes, err
		}
		for _, entry := range dirEntry {
			re := regexp.MustCompile(`[-]?\d[\d,]*[\.]?[\d{2}]*`)
			FindAllString := re.FindAllString(entry.Name(), -1)
			if len(FindAllString) > 0 {
				var (
					title    string
					isRename bool
					newEntry string
					err      error
				)

				if !entry.IsDir() &&
					strings.HasPrefix(entry.Name(), "[CR]") || strings.HasPrefix(entry.Name(), "S"+FindAllString[0]) &&
					strings.HasSuffix(entry.Name(), ".ts") || strings.HasSuffix(entry.Name(), ".ass") ||
					strings.HasSuffix(entry.Name(), ".mp4") || strings.HasSuffix(entry.Name(), ".mp3") {
					if strings.HasPrefix(entry.Name(), "S"+FindAllString[0]) {
						title = strings.Replace(strings.ReplaceAll(strings.Replace(strings.Replace(strings.Split(entry.Name(), "_")[4], ".ass", "", 1), ".mp4", "", 1), "+", " "), ".mp3", "", 1)
						isRename = true
					} else {
						title = strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Split(strings.Split(entry.Name(), " - ")[0], "] ")[1], "_", ":", 1), ".ass", "", 1), ".mp4", "", 1), ".mp3", "", 1)
						isRename = false
					}

					if !ContainsString(titles, title) {
						anime.Id = gocql.UUID(uuid.New())
						anime.Title = title
						titles = append(titles, title)
						animes = append(animes, anime)
					}

					if isRename {
						newEntry = entry.Name()
					} else {
						newEntry, err = renameFile(entry.Name())
						if err != nil {
							return animes, err
						}
					}

					if err = os.Rename(path.Name()+"/"+entry.Name(), path.Name()+"/"+newEntry); err != nil {
						return animes, err
					}

					if strings.HasSuffix(newEntry, ".mp4") {
						if err := Mp4ToMp3(path.Name() + "/" + newEntry); err != nil {
							return animes, err
						} else if err := Mp4ToAllQuality(path.Name()+"/"+newEntry, strings.Trim(strings.Split(newEntry, "_")[3], "p")); err != nil {
							return animes, err
						}
					}

					for key := 0; key < len(animes); key++ {
						if animes[key].Title == title {
							seasonNumber, err := strconv.Atoi(strings.Trim(strings.Split(newEntry, "_")[0], "S"))
							if err != nil {
								return animes, err
							}

							episodeNum, err := strconv.Atoi(strings.Trim(strings.Split(newEntry, "_")[1], "E"))
							if err != nil {
								return animes, err
							}

							lang := strings.Split(strings.ReplaceAll(strings.Split(newEntry, "_")[2], "+", " "), " cc")[0]
							if !ContainsString(animes[key].Lang, lang) {
								animes[key].Lang = append(animes[key].Lang, lang)
							}

							quality, err := strconv.Atoi(strings.Split(strings.Split(newEntry, "_")[3], "p")[0])
							if err != nil {
								return animes, err
							}
							if !ContainsInt(animes[key].Quality, quality) && strings.HasSuffix(newEntry, ".mp4") {
								animes[key].Quality = append(animes[key].Quality, quality)
							}

							var s Season
							s.Season_number = seasonNumber

							var e Episode
							e.Id = gocql.UUID(uuid.New())
							e.Season_number = s.Season_number
							e.Episode_number = episodeNum

							var sub Sub
							sub.Lang = strings.ReplaceAll(strings.Split(newEntry, "_")[2], "+", " ")
							sub.Path = path.Name() + "/" + newEntry
							var dub Dub
							dub.Lang = strings.ReplaceAll(strings.Split(newEntry, "_")[2], "+", " ")
							dub.Path = path.Name() + "/" + newEntry
							dub.Quality = quality

							if !containsSeason(animes[key].Seasons, s) {
								animes[key].Seasons = append(animes[key].Seasons, s)
							}

							if len(animes[key].Seasons) < 1 {
								return animes, err
							}

							for seasonKey := 0; seasonKey < len(animes[key].Seasons); seasonKey++ {
								if !containsEpisode(animes[key].Seasons[seasonKey].Episodes, e) && animes[key].Seasons[seasonKey].Season_number == e.Season_number {
									animes[key].Seasons[seasonKey].Episodes = append(animes[key].Seasons[seasonKey].Episodes, e)
								}

								if len(animes[key].Seasons[seasonKey].Episodes) < 1 {
									return animes, err
								}

								for episodeKey := 0; episodeKey < len(animes[key].Seasons[seasonKey].Episodes); episodeKey++ {
									var epLang EpisodeLang
									newLang := strings.Replace(lang, " cc", "", 1)
									epLang.Lang = newLang
									var typeFile string
									if strings.HasSuffix(newEntry, ".ass") {
										typeFile = "sub"
									} else if strings.HasSuffix(newEntry, ".mp4") {
										typeFile = "video"
									} else if strings.HasSuffix(newEntry, ".mp3") {
										typeFile = "dub"
									}

									if strings.Contains(newEntry, "-cc") && typeFile == "sub" {
										typeFile = "cc"
									}

									epLang.Type = append(epLang.Type, typeFile)
									lang_e := animes[key].Seasons[seasonKey].Episodes[episodeKey].Lang
									if !containsEpisodeLang(lang_e, epLang) {
										animes[key].Seasons[seasonKey].Episodes[episodeKey].Lang = append(lang_e, epLang)
									}
									for x, str := range lang_e {
										if strings.Contains(str.Lang, newLang) {
											if !ContainsString(str.Type, typeFile) {
												lang_e[x].Type = append(lang_e[x].Type, typeFile)
											}
										}
									}

									if !ContainsInt(animes[key].Seasons[seasonKey].Episodes[episodeKey].Quality, quality) && animes[key].Seasons[seasonKey].Episodes[episodeKey].Episode_number == e.Episode_number && strings.HasSuffix(newEntry, ".mp4") {
										animes[key].Seasons[seasonKey].Episodes[episodeKey].Quality = append(animes[key].Seasons[seasonKey].Episodes[episodeKey].Quality, quality)
									}

									if strings.HasSuffix(newEntry, ".mp4") && !containsDub(animes[key].Seasons[seasonKey].Episodes[episodeKey].Dubbing, dub) && animes[key].Seasons[seasonKey].Episodes[episodeKey].Episode_number == e.Episode_number {
										animes[key].Seasons[seasonKey].Episodes[episodeKey].Dubbing = append(animes[key].Seasons[seasonKey].Episodes[episodeKey].Dubbing, dub)
									}

									if strings.HasSuffix(newEntry, ".ass") && !containsSub(animes[key].Seasons[seasonKey].Episodes[episodeKey].Subtitles, sub) && animes[key].Seasons[seasonKey].Episodes[episodeKey].Episode_number == e.Episode_number {
										animes[key].Seasons[seasonKey].Episodes[episodeKey].Subtitles = append(animes[key].Seasons[seasonKey].Episodes[episodeKey].Subtitles, sub)
									}

									if strings.HasSuffix(newEntry, ".mp3") && !containsSub(animes[key].Seasons[seasonKey].Episodes[episodeKey].Mp3, sub) && animes[key].Seasons[seasonKey].Episodes[episodeKey].Episode_number == e.Episode_number {
										animes[key].Seasons[seasonKey].Episodes[episodeKey].Mp3 = append(animes[key].Seasons[seasonKey].Episodes[episodeKey].Mp3, sub)
									}
								}
							}
						}
					}
				}
			}
		}

		return animes, nil
	} else {
		return animes, errors.New(input + " ce n'est pas un dossier")
	}
}

func Mp4ToAllQuality(input string, currentQuality string) error {
	if strings.HasSuffix(input, ".mp4") {
		if _, err := os.Stat(input); err != nil {
			return err
		}

		cmd := exec.Command("ffprobe",
			"-i", input,
			"-show_streams",
			"-select_streams", "a",
			"-of", "json",
			"-loglevel", "error",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return err
		}
		var stream FFprobeShowStreamJson
		json.Unmarshal(out, &stream)

		currentQualityInt, err := strconv.Atoi(currentQuality)
		if err != nil {
			return err
		}

		if currentQualityInt > 1080 {
			return errors.New("Mp4ToAllQuality: la qualité de cette vidéo est supérieur à 1920x1080 pixels")
		}

		pixelslice := []Quality{}
		if currentQualityInt == 1080 {
			pixelslice = append(pixelslice, Quality{"1920", "1080", "8"}, Quality{"1280", "720", "5"}, Quality{"854", "480", "2.5"})
		} else if currentQualityInt == 720 {
			pixelslice = append(pixelslice, Quality{"1280", "720", "5"}, Quality{"854", "480", "2.5"})
		} else if currentQualityInt == 480 {
			return nil
		} else {
			return errors.New("Mp4ToAllQuality-useless: la qualité n'est ni de la 1080, 720 ou 480p")
		}

		id := uuid.New()
		for _, quality := range pixelslice {
			var copyInput string
			if len(stream.Streams) > 0 && quality.Height == currentQuality {
				copyInput = strings.Replace(input, ".mp4", "", 1) + "_" + id.String() + ".mp4"
				if err := CopyFile(input, copyInput); err != nil {
					return err
				}
				if err := os.Remove(input); err != nil {
					return err
				}
			} else {
				copyInput = input
			}

			output := strings.Replace(input, currentQuality+"p", quality.Height+"p", 1)
			_, err := os.Stat(output)
			if os.IsNotExist(err) {
				cmd := exec.Command("ffmpeg",
					"-i", copyInput,
					"-c", "h264_nvenc",
					"-vf",
					"scale="+quality.Width+":"+quality.Height,
					"-b:v", quality.Bitrate+"M",
					"-an",
					output,
				)
				if err := cmd.Run(); err != nil {
					return err
				}
			}
		}

		if _, err := os.Stat(strings.Replace(input, ".mp4", "", 1) + "_" + id.String() + ".mp4"); err == nil {
			if err := os.Remove(strings.Replace(input, ".mp4", "", 1) + "_" + id.String() + ".mp4"); err != nil {
				return err
			}
		}

		return nil
	} else {
		return nil
	}
}

func Mp4ToMp3(input string) error {
	if strings.HasSuffix(input, ".mp4") {
		if _, err := os.Stat(input); err != nil {
			return err
		}

		cmd := exec.Command("ffprobe",
			"-i", input,
			"-show_streams",
			"-select_streams", "a",
			"-of", "json",
			"-loglevel", "error",
		)

		out, err := cmd.CombinedOutput()
		if err != nil {
			return err
		}
		var stream FFprobeShowStreamJson
		json.Unmarshal(out, &stream)

		_, err = os.Stat(strings.Replace(input, ".mp4", ".mp3", 1))
		if len(stream.Streams) > 0 && os.IsNotExist(err) {
			cmd = exec.Command("ffmpeg",
				"-i", input,
				"-vn",
				strings.Replace(input, ".mp4", ".mp3", 1),
			)
			if err := cmd.Run(); err != nil {
				return err
			}
		} else {
			return nil
		}
		return nil
	} else {
		return nil
	}
}

func CopyFile(src, dst string) (err error) {
	sfi, err := os.Stat(src)
	if err != nil {
		return
	}
	if !sfi.Mode().IsRegular() {
		return errors.New("CopyFile: non-regular source file " + sfi.Name() + " (" + sfi.Mode().String() + ")")
	}
	dfi, err := os.Stat(dst)
	if err != nil {
		if !os.IsNotExist(err) {
			return
		}
	} else {
		if !(dfi.Mode().IsRegular()) {
			return errors.New("CopyFile: non-regular destination file " + dfi.Name() + " (" + dfi.Mode().String() + ")")
		}
		if os.SameFile(sfi, dfi) {
			return
		}
	}
	if err = os.Link(src, dst); err == nil {
		return
	}
	err = copyFileContents(src, dst)
	return
}

func copyFileContents(src, dst string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return
	}
	defer func() {
		cerr := out.Close()
		if err == nil {
			err = cerr
		}
	}()
	if _, err = io.Copy(out, in); err != nil {
		return
	}
	err = out.Sync()
	return
}

func renameFile(input string) (string, error) {
	split := strings.Split(input, " - ")
	title := strings.Replace(strings.ReplaceAll(strings.Trim(split[0], "[CR] "), " ", "+"), "_", "-", 1)
	lang := strings.Split(split[1], ".")[1]
	season := strings.Trim(strings.Split(strings.Replace(strings.Split(split[1], " ")[0], "E", "_E", 1), "_")[0], "S")
	episode := strings.Trim(strings.Split(strings.Replace(strings.Split(split[1], " ")[0], "E", "_E", 1), "_")[1], "E")
	quality := strings.Trim(strings.Trim(strings.Trim(strings.Split(strings.Split(split[1], " ")[1], ".")[0], "["), "]"), "p")
	if strings.HasSuffix(input, ".ts") {
		// -> Example : [CR] SPY x FAMILY - S01E01 [1080p].Japanese.ts it's rename to
		// -> S01_E01_Japanese_1080p.mp4
		return "S" + season + "_E" + episode + "_" + lang + "_" + quality + "p_" + title + ".mp4", nil
	} else if strings.HasSuffix(input, ".ass") && strings.Contains(input, ".cc") {
		// -> Example : [CR] SPY x FAMILY - S01E01 [1080p].01.spa-419.Latin American Spanish.cc.ass it's rename to
		// -> S01_E01_Latin-American-Spanish-cc_1080p.mp4{
		lang = strings.ReplaceAll(strings.Split(split[1], ".")[3], " ", "+")
		return "S" + season + "_E" + episode + "_" + lang + "-cc" + "_" + quality + "p_" + title + ".ass", nil
	} else if strings.HasSuffix(input, ".ass") {
		// -> Example : [CR] SPY x FAMILY - S01E01 [1080p].02.spa-419.Latin American Spanish.ass it's rename to
		// -> S01_E01_Latin-American-Spanish_1080p.mp4
		lang = strings.ReplaceAll(strings.Split(split[1], ".")[3], " ", "+")
		return "S" + season + "_E" + episode + "_" + lang + "_" + quality + "p_" + title + ".ass", nil
	}
	// Split result by "_" to get info like 0 = season, 1 = episode, 2 = lang, 3 quality, 4 = title
	return "", errors.New("RenameFile: ce n'est ni un fichier TypeScript ni un fichier ASS")
}

func containsDub(s []Dub, str Dub) bool {
	for _, v := range s {
		if v.Path == str.Path {
			return true
		}
	}
	return false
}

func containsSub(s []Sub, str Sub) bool {
	for _, v := range s {
		if v.Path == str.Path {
			return true
		}
	}
	return false
}

func containsEpisodeLang(s []EpisodeLang, str EpisodeLang) bool {
	for _, v := range s {
		if v.Lang == str.Lang {
			return true
		}
	}
	return false
}

func containsEpisode(s []Episode, str Episode) bool {
	for _, v := range s {
		if v.Episode_number == str.Episode_number {
			return true
		}
	}
	return false
}

func containsSeason(s []Season, str Season) bool {
	for _, v := range s {
		if v.Season_number == str.Season_number {
			return true
		}
	}
	return false
}

func ContainsString(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}
	return false
}

func ContainsInt(s []int, str int) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}
	return false
}

/*func isFileAlreadyUse(input string) (string, bool) {
	id := uuid.New()
	var oui bool
	var non = ""
	if _, err := os.Open(input); err != nil {
		oui = true
	} else if err := os.Rename(input, strings.Replace(input, ".mp4", "", 1)+"_rename-"+id.String()); err != nil {
		e := err.Error()
		if strings.Contains(e, "used by another process") {
			oui = true
		}
	} else {
		non = strings.Replace(input, ".mp4", "", 1) + "_rename-" + id.String()
		oui = false
	}
	return non, oui
}*/
