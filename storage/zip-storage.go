package storage

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
)

type ZipStorage struct {
	*Storage
}

const EmptyZipMsg string = "архив пуст"
const zipDataFileName string = "data"
const badZipMsg string = "архив не содержит файл - " + zipDataFileName
const badZipData string = "ошибка чтения файла " + zipDataFileName

func NewZip(filename string) *ZipStorage {
	return &ZipStorage{Storage: &Storage{filename}}
}

func (s *ZipStorage) Save(data []byte) error {
	f, err := os.Create(s.GetFileName())
	if err != nil {
		return err
	}
	defer f.Close()

	writer := zip.NewWriter(f)
	defer writer.Close()

	dataFile, err := writer.Create(zipDataFileName)
	if err != nil {
		return err
	}

	_, err = dataFile.Write(data)
	return err
}

func (s *ZipStorage) Load() ([]byte, error) {
	r, err := zip.OpenReader(s.GetFileName())
	if err != nil {
		return nil, err
	}
	defer r.Close()

	if len(r.File) == 0 {
		return nil, errors.New(EmptyZipMsg)
	}

	var file *zip.File

	for _, f := range r.File {
		if f.Name == zipDataFileName {
			file = f
		}
	}

	if file == nil {
		return nil, errors.New(badZipMsg)
	}

	data, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", badZipData, err)
	}
	defer data.Close()

	return io.ReadAll(data)
}
