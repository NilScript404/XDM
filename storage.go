package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
)

type DownloadOffset struct {
	DownloadStartOffset int64
	DownloadEndOffset   int64
}

type Download struct {
	Index           int
	file            *os.File
	Name            string
	Link            string
	Path            string
	DownloadedSize  int64
	Chunks          int64
	Size            int64
	Parts           map[int64]int64
	Offsets         map[int64]DownloadOffset
	PartNeedsResume map[int64]bool
	DefValue        int64
	EndValue        int64
	StartDate       string
	EndDate         string
	IsFailed        bool
	IsFinished      bool
	IsPaused        bool
}

type DownloadContext struct {
	PartsContexts   map[int64]context.Context
	PartsCancelFunc map[int64]context.CancelFunc
}

type ProgressReader struct {
	Reader    io.ReadCloser
	download  *Download
	start     int64
	index     int
	partIndex int64
	file      *os.File
}

func UpdateSpeed(download *Download) {
	for {
		speedstr := ""

		if download.IsFinished {
			fyne.Do(func() { SetDownloadLabelSpeed(speedstr, download.Index) })
			return
		}

		start := download.DownloadedSize
		time.Sleep(time.Millisecond * 200)
		end := download.DownloadedSize

		speed := ((end - start) / 1000) * 5
		speedstr = strconv.FormatInt(speed, 10) + " KB"

		fyne.Do(func() { SetDownloadLabelSpeed(speedstr, download.Index) })
	}
}

func (pr *ProgressReader) Read(p []byte) (n int, err error) {
	n, erro := pr.Reader.Read(p)

	updateDownloadFieldsMutex.Lock()

	r, err := pr.file.WriteAt(p[:n], pr.download.Offsets[int64(pr.partIndex)].DownloadStartOffset)
	if err != nil {
		fmt.Println(err)
		return r, err
	}

	pr.download.DownloadedSize += int64(r)

	start := pr.download.Offsets[int64(pr.partIndex)].DownloadStartOffset
	end := pr.download.Offsets[int64(pr.partIndex)].DownloadEndOffset
	pr.download.Offsets[int64(pr.partIndex)] = DownloadOffset{DownloadStartOffset: start + int64(r),
		DownloadEndOffset: end}

	updateDownloadFieldsMutex.Unlock()

	fyne.Do(func() {
		go UpdateProgressBars(pr.index)
	})

	return n, erro
}

func (pr *ProgressReader) Close() error {
	return pr.Reader.Close()
}
