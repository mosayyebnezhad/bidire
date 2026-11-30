package persistancy

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {

	wd, _ := os.Getwd()

	path := fmt.Sprintf("%s/bidire/source", wd)

	// os.MkdirAll(path, 0777)

	// os.Expand()

	CreateDatabase(path)

}

func CreateDatabase(root string) error {

	fmt.Println(root)
	err := os.MkdirAll(root, 0755)
	if err != nil {
		return err
	}

	dbPath := filepath.Join(root, "database.bidere")

	file, err := os.OpenFile(
		dbPath,
		os.O_CREATE|os.O_RDWR,
		0644,
	)
	if err != nil {
		return err
	}
	defer file.Close()

	// اگر فایل تازه ساخته شده Header را بنویس
	stat, _ := file.Stat()
	if stat.Size() == 0 {
		file.WriteString("BIDIRE")
	}

	return nil
}
