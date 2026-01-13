package dotenv

import "os"

const PackageName = "dotenv"

func Read() {
	os.Environ()
}
