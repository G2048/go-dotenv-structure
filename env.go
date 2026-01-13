package env

import (
	"fmt"

	dotenv "github.com/G2048/go-dotenv-structure/src/pkg/dotenv"
)

func main() {
	dotenv.Read()
	fmt.Println(dotenv.PackageName)
}
