package functions

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type FileHeader struct {
	Filename string
	Header   textproto.MIMEHeader
	Size     int64
	// contains filtered or unexported fields
}

func HelloHandler(path string, file io.Reader, FileHeader *multipart.FileHeader, err error) (error, string) {
	//fmt.Println(file,FileHeader)
	var a string

	fmt.Println("====================================================")

	err = os.MkdirAll(path, os.ModePerm)
	if err != nil {
		fmt.Println("make dirrr ", err)

	}
	s := time.Now().UnixNano()

	// Create a new file in the uploads directory
	dst, err := os.Create(fmt.Sprintf(path+"%d%s", s, filepath.Ext(FileHeader.Filename)))
	if err != nil {
		fmt.Println(err, "dst err")
	}

	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {

	}
	fmt.Println("uploaded")
	a = strconv.Itoa(int(s)) + filepath.Ext(FileHeader.Filename)

	//w.Header().Add(HeaderContentTypeJson())

	if err != nil {
		fmt.Println(err, "_______________________________________")
		//return err
	}
	return err, a
}
func HelloHandler2(uploadDir string, file multipart.File, fileHeader *multipart.FileHeader, err error) (string, error) {
	if err != nil {
		return "", err
	}

	// Generate a unique filename (or keep original)
	filePath := uploadDir + "/" + fileHeader.Filename

	// Save the file to the server
	outFile, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	// Copy the uploaded file to the destination
	_, err = io.Copy(outFile, file)
	if err != nil {
		return "", err
	}

	return filePath, nil // Ensure this is a string representing the file path
}
