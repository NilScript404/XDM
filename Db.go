package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"net/url"
	"os"
	"path"
)

func InitializeDownloadDB() {
	_, e := os.Stat("Downloads")
	if e != nil {
		CreateDownloadDB()
		fmt.Println(" On Initialze DownloadDB")
	}
}

func CreateDownloadDB() {
	f, err := os.Create("Downloads")
	if err != nil {
		fmt.Println("On Create DownloadDB")
	}

	f.Close()
}

func OpenDB() {
	path := GetDbPath()
	downloadFile, _ = os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0666)
}

func ResetDB() {
	err := os.Truncate("Downloads", 0)
	if err != nil {
		fmt.Println(err)
	}
}

func EncodeDownloadDB() {
	var buff bytes.Buffer

	enc := gob.NewEncoder(&buff)
	err := enc.Encode(downloads)
	if err != nil {
		fmt.Println(err)
	}

	downloadFile.Seek(0, 0)

	_, e := downloadFile.Write(buff.Bytes())
	if e != nil {
		fmt.Println(e)
	}

	err = downloadFile.Sync()
	if err != nil {
		fmt.Println(err)
	}
}

func DecodeDownloadDB() {
	by, errr := os.ReadFile("Downloads")
	if errr != nil {
		fmt.Println(errr)
	}

	r := bytes.NewReader(by)

	dec := gob.NewDecoder(r)
	err := dec.Decode(&downloads)
	if err != nil {
		fmt.Println(err)
	}
}

func GetDbPath() string {
	path, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
	}

	path = path + "/Downloads"
	return path
}

func GetDbStat() {
	f, err := downloadFile.Stat()
	if err != nil {
		fmt.Println(err)
	}

	fmt.Printf("file size: %d\n", f.Size())
}

func UpdateDatabaseState() {
	ResetDB()
	EncodeDownloadDB()
}

func GetOrOpenDownloadFile(download *Download) (*os.File, error) {
	if download.file != nil {
		return download.file, nil
	}

	f, err := os.OpenFile(download.Path, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return nil, err
	}

	download.file = f
	return f, nil
}

func OpenDownloadFile(name string) *os.File {
	fileToWriteTo, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	return fileToWriteTo
}

func CreateDownloadFile(path string, fileName string) *os.File {
	file, e := os.Create(path)
	if e != nil {
		fmt.Println(e)
	}

	return file
}

func GetDownloadFilePath(filepath string, name string) string {
	finalPath := path.Join(filepath, name)
	return finalPath
}

func GetDownloadFilename(download *Download) string {
	u, _ := url.QueryUnescape(download.Link)
	s := path.Base(u)
	return s
}

// Misc
func StartDB() {
	InitializeDownloadDB()
	OpenDB()
	DecodeDownloadDB()
}
