package dotenv

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

var expectedFields = []string{"AWS_ENDPOINT_URL", "AWS_ACCESS_KEY", "AWS_SECRET_KEY", "AWS_REGION", "AWS_BUCKET_NAME", "OUTPUT_DIR"}

func createDotenvFile() {
	content := `AWS_ENDPOINT_URL=https://storage.yandexcloud.net/
AWS_ACCESS_KEY=YhlsAJiAIAVWMFDTrSpqLKt
AWS_SECRET_KEY=YGe;M5ED6-kbPQtSg7myDMajh_xvBl1T60HLqi
AWS_REGION=ru-central1
AWS_BUCKET_NAME=bucketname
OUTPUT_DIR="IT"

`
	file, err := os.OpenFile(".env", os.O_CREATE|os.O_RDWR, 0777)
	if err != nil {
		panic(fmt.Sprintf("Cannot create .env file! Causing: %s\n", err.Error()))
	}
	defer file.Close()

	fmt.Println("Fill .env file...")
	var buf = []byte(content)
	_, err = file.Write(buf)
	if err != nil {
		panic(fmt.Sprintf("Cannot write to .env file! Causing: %s\n", err.Error()))
	}
}
func deleteDotenvFile() {
	err := os.Remove(".env")
	if err != nil {
		panic("Cannot remove .env file!")
	}
}
func TestReadDotenv(t *testing.T) {
	// osenvs := os.Environ()
	// t.Logf("%+#v\n", osenvs)
	createDotenvFile()
	defer deleteDotenvFile()

	// Key=Value pairs
	dotenvs := read_dotenv()
	t.Logf("dotenvs=%+#v\n", dotenvs)
	if dotenvs == nil {
		t.Error("dotenvs is nil!")
	}
	if len(dotenvs) == 0 {
		t.Error("dotenvs is empty!")
	}

	envMap := getEnvMap(dotenvs)
	t.Logf("envMap=%+#v\n", envMap)

	for _, expected := range expectedFields {
		_, ok := envMap[expected]
		if !ok {
			t.Errorf("Expected Field %s is not found!\n", expected)
		}
	}

	var envpairs = make(map[string]string)
	for _, pairs := range dotenvs {
		pair := strings.SplitN(pairs, "=", 2)
		t.Logf("%+#v\n", pair)
		if len(pair) > 1 {
			envpairs[pair[0]] = pair[1]
		}
	}

	for _, env := range slices.Sorted(maps.Keys(envpairs)) {
		_, ok := envMap[env]
		if !ok {
			t.Errorf("The env=%s, is not found in envMap!\n", env)
		}
	}
}

func TestLoadDotenv(t *testing.T) {
	const expected = "AWS_ENDPOINT_URL=localhost"
	dotenvs := []string{expected}
	dotEnvMap := getEnvMap(dotenvs)
	load_dotenv(dotEnvMap)

	osEnvs := os.Environ()
	if !slices.Contains(osEnvs, expected) {
		t.Errorf("os.Environ() not containt expected string! os.Environ()=%#+v\n", osEnvs)
	}
}
