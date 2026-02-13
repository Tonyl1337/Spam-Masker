package main

import (
	"os"
	"spam-masker/spammask" 
)

func main()  {
	args := os.Args[1:]
	if len(args) == 0 {
		panic("Usage: spam-masker <input_file> [output_file]")
	}

	inputPath := args[0]
	outputPath := "output.txt" // значение по умолчанию
	if len(args) > 1 {
		outputPath = args[1]
	}

	// Создаём зависимости
	prod := spammask.NewFileProducer(inputPath)
	pres := spammask.NewFilePresenter(outputPath)

	// Собираем сервис
	svc := spammask.NewService(prod, pres)

	// Запускаем
	if err := svc.Run(); err != nil {
		panic(err)
	}
}