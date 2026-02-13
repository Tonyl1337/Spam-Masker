package spammask

import ("os")
	


// presenter — интерфейс для вывода результата

type presenter interface {
	present([]string) error
}

type FilePresenter struct {
	outputPath string
}

func NewFilePresenter(path string) *FilePresenter {
	return &FilePresenter{outputPath: path}
}


func (fp *FilePresenter) present(lines []string) error {
	file, err := os.Create(fp.outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range lines {
		if _, err := file.WriteString(line + "\n"); err != nil {
			return err
		}
	}
	return nil
}