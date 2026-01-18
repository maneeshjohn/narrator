package utils

import (
	"io"
	"mime/multipart"
	"os"

	"github.com/timsims/pamphlet"
)

func HandleError(err error) {
	if err != nil {
		panic(err)
	}
}

func multipartFileToOsFile(file multipart.File) (*os.File, error) {
	f, err := os.CreateTemp("", "epub-*.epub")
	if err != nil {
		return nil, err
	}

	_, err = io.Copy(f, file)
	if err != nil {
		return nil, err
	}

	_, err = f.Seek(0, 0)
	if err != nil {
		return nil, err
	}

	return f, nil
}

func chunkText(text string, size int) []string {
	// Basic logic to split string into slices of 'size'
	var chunks []string
	for i := 0; i < len(text); i += size {
		end := i + size
		if end > len(text) {
			end = len(text)
		}
		chunks = append(chunks, text[i:end])
	}
	return chunks
}

func ParseEpub(file *multipart.FileHeader) {
	f, err := file.Open()
	HandleError(err)

	osFile, err := multipartFileToOsFile(f)
	HandleError(err)
	defer f.Close()

	parser, err := pamphlet.OpenFile(osFile)
	HandleError(err)

	book := parser.GetBook()
	var chunks []string
	for _, chapter := range book.Chapters {
		text, err := chapter.GetContent()
		HandleError(err)
		chunks = append(chunks, text)
	}

	// TODO: get summary for each chunks and get the final combines summary
}
