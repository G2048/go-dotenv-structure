package dotenv

import (
	"fmt"
	"os"
	"strings"
)

const PackageName = "dotenv"

type EnvMap map[string]string

func getEnvMap(rawEnvs []string) EnvMap {
	var envMap EnvMap = make(EnvMap)
	for _, rawPair := range rawEnvs {
		pairs := strings.SplitN(rawPair, "=", 2)
		switch {
		case pairs == nil:
			panic(fmt.Sprintf("Error by getEnvMap():\tCannot split the second env var: %+#v", rawPair))
		case len(pairs) > 2:
			panic(fmt.Sprintf("Error by getEnvMap():\nSplit more than 2 pieces: %+#v", pairs))
		case len(pairs) > 1:
			envMap[pairs[0]] = pairs[1]
		default:
			panic(fmt.Sprintf("Error by getEnvMap():\nUnknow error: %+#v", rawPair))
		}
	}
	return envMap
}

func readfile(envfile string) []string {
	if envfile == "" {
		panic("Env file is not set!")
	}
	file, err := os.Open(envfile)
	if os.ModeCharDevice.IsDir() {
		panic(fmt.Sprintf("envfile=%s is dir!\n", envfile))
	}

	if err != nil {
		panic(fmt.Sprintf("Error by opening .env file: %s", err.Error()))
	}
	defer file.Close()

	var buf []byte = make([]byte, 20)
	var rawfileInternals []byte
	for {
		n, err := file.Read(buf)
		if n == 0 {
			break
		}
		if err != nil {
			panic(fmt.Sprintf("Error by reading .env file: %s", err.Error()))
		}
		rawfileInternals = append(rawfileInternals, buf[:n]...)
	}

	// contactenate all bytes to single string
	var fullfile string
	for _, piece := range rawfileInternals {
		fullfile += string(piece)
	}
	// split by lines
	var fileInternals []string
	fileInternals = strings.Split(fullfile, "\n")
	if len(fileInternals) < 1 {
		panic("Error by reading .env file: file is empty!")
	}
	// remove last element that is "\n"
	var cleanFileInternals []string = make([]string, 0)
	for _, element := range fileInternals {
		if element != "" {
			cleanFileInternals = append(cleanFileInternals, element)
		}
	}
	return cleanFileInternals
}
func read_dotenv() []string {
	return readfile(".env")
}
func load_dotenv(envMap EnvMap) {
	for k, v := range envMap {
		os.Setenv(k, v)
	}
}
func Read() {
	// osenvs := os.Environ()
	// osEnvMap := getEnvMap(osenvs)

	dotenvs := read_dotenv()
	dotEnvMap := getEnvMap(dotenvs)
	load_dotenv(dotEnvMap)
}
