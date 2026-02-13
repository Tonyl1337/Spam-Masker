package spammask


import (
	"bufio"
	"os"
)
	


//producer - интерфейс для получения данных
type producer interface {
	produce() ([]string, error)
}

type FileProducer struct {
	filePath string
}

func NewFileProducer(path string) *FileProducer {
	return &FileProducer{filePath: path}
}

func (fp *FileProducer) produce() ([]string, error) {
	file, err := os.Open(fp.filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}