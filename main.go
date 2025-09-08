package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	fmt.Println("hello world")
	// ResetDB()
	// Start()
	// time.Sleep(time.Second * 4)
}

func Start() {
	StartDB()
	InitializeContexts()
	for _, v := range downloads {
		fmt.Println(v)
	}

	myApp = app.New()
	mainWindow = InitializeMainWindow()

	fyne.Do(func() { SetupProgressBars() })
	fyne.Do(func() { UpdateDownloadsStatusLabels() })
	mainWindow.SetMaster()
	mainWindow.ShowAndRun()
}

// Download Management Functions
func AddDownload(link string, name string, chunks string, path string) {
	validatedChunks := GetValidatedChunksInput(chunks)
	validatedLink := link

	d := ConstructDownload(validatedLink, name, validatedChunks, path)
	d.Index = len(downloads)
	TryToStart(d)
}

func TryToStart(download *Download) {
	AddDownloadToContainers(download)

	if CanStart(download) {
		AddDownloadContext(download)
		StartDownload(download)
	}

	UpdateDownloadStatus(download)
	fyne.Do(func() {
		UpdateDownloadsStatusLabels()
	})
}

func TryToResume(download *Download) {
	if CanStart(download) {
		fyne.Do(func() {
			SetDownloadLabelStatus("Downloading", download.Index)
		})
		AddDownloadContext(download)
		ResumeDownload(download)
	}

	UpdateDownloadStatus(download)
	fyne.Do(func() {
		UpdateDownloadsStatusLabels()
	})
}

func StartDownload(download *Download) {
	_, err := GetOrOpenDownloadFile(download)
	if err != nil {
		fmt.Println(err)
	}

	go UpdateSpeed(download)

	for i := int64(0); i < download.Chunks; i++ {
		partwg.Add(1)
		go downloadPart(download, i)
	}
	partwg.Wait()

	UpdateDownloadState(download)
	UpdateDatabaseState()
}

func ResumeDownload(download *Download) {
	_, err := GetOrOpenDownloadFile(download)
	if err != nil {
		fmt.Println("Could not re-open file for resume:", err)
		return
	}

	fmt.Println(download.Offsets)
	for part, needsResume := range download.PartNeedsResume {
		if needsResume {
			partwg.Add(1)
			go ResumePart(download, part)
		}
	}
	partwg.Wait()

	UpdateDownloadState(download)
	UpdateDatabaseState()
}

func downloadPart(download *Download, i int64) {
	byteRange := GetNewDownloadRangeHeaderValue(download, i)

	resp, err := PerformPartDownload(download, DownloadsContexts[download.Index].PartsContexts[i], byteRange)
	if err != nil {
		fmt.Println(err)
		partwg.Done()
		return
	}
	defer resp.Body.Close()

	progressReader := &ProgressReader{
		Reader:    resp.Body,
		download:  download,
		index:     download.Index,
		partIndex: i,
		file:      download.file,
		start:     download.Offsets[i].DownloadStartOffset,
	}

	_, err = io.Copy(io.Discard, progressReader)
	if err != nil {
		fmt.Println("Error reading part data from stream:", err)
	}

	ManageDownloadPartState(download, i)
	partwg.Done()
}

func ResumePart(download *Download, i int64) {
	fmt.Println("started resume")
	byteRange := GetResumeRangeHeader(download, i)
	fmt.Println(byteRange)

	resp, err := PerformPartDownload(download, DownloadsContexts[download.Index].PartsContexts[i], byteRange)
	if err != nil {
		partwg.Done()
		return
	}
	defer resp.Body.Close()

	progressReader := &ProgressReader{
		Reader:    resp.Body,
		download:  download,
		index:     download.Index,
		partIndex: i,
		file:      download.file,
		start:     download.Offsets[i].DownloadStartOffset,
	}

	_, err = io.Copy(io.Discard, progressReader)
	if err != nil {
		fmt.Println("Error reading part data from stream:", err)
	}

	ManageDownloadPartState(download, i)

	partwg.Done()
}

func PerformPartDownload(download *Download, ctx context.Context, byteRange string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", download.Link, nil)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	req.Header.Add("Range", byteRange)

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	return res, nil
}

// Download State and Context Management
func UpdateDownloadStatus(download *Download) {
	updateDownloadStateMutex.Lock()
	for i, v := range downloads {
		if v.PartNeedsResume[int64(i)] == true {
			download.IsPaused = true
			download.IsFinished = false
			download.IsFailed = false
			return
		}
	}

	if download.Size == download.DownloadedSize {
		download.IsPaused = false
		download.IsFinished = true
		download.IsFailed = false

		download.EndDate = time.Now().Format(time.DateTime)
	}

	if !download.IsFinished && !download.IsPaused {
		download.IsFailed = true
	}

	updateDownloadStateMutex.Unlock()
}

func UpdateDownloadState(download *Download) {
	if download.Size == download.DownloadedSize {
		download.IsFinished = true
		download.EndDate = time.Now().Format(time.DateTime)
	}

	for i, v := range downloads {
		if v.Link == download.Link {
			downloads[i] = nil
			downloads[i] = download
			fmt.Println("Updated download:")
			fmt.Println(downloads[i])
		}
	}
}

func ManageDownloadPartState(download *Download, index int64) {
	updateDownloadFieldsMutex.Lock()
	defer updateDownloadFieldsMutex.Unlock()

	if download.Offsets[index].DownloadStartOffset < download.Offsets[index].DownloadEndOffset {
		fmt.Println(download.Offsets[index].DownloadStartOffset)
		fmt.Println(download.Offsets[index].DownloadEndOffset)
		download.IsPaused = true
		download.PartNeedsResume[index] = true
	} else {
		download.IsPaused = false
		download.PartNeedsResume[index] = false
	}
}

func AddDownloadContext(download *Download) {
	ctxs, cancels := GetPartsContexts(download.Chunks)
	downloadctx := &DownloadContext{
		PartsContexts:   ctxs,
		PartsCancelFunc: cancels,
	}

	if !download.IsFinished {
		DownloadsContexts = append(DownloadsContexts, nil)
	}
	DownloadsContexts[download.Index] = downloadctx
}

func RemoveDownloadContexts(index int64, chunks int64) {
	fyne.Do(func() {
		SetDownloadLabelStatus("Paused", int(index))
	})

	downloadctx := DownloadsContexts[index]
	for i := int64(0); i < chunks; i++ {
		downloadctx.PartsCancelFunc[i]()
		fmt.Printf("stopped part %d \n", i)
	}
}

func AddDownloadToContainers(download *Download) {
	fyne.Do(func() {
		AddDownloadToDownloadContainer(download)
	})
	fyne.Do(func() {
		SetDownloadLabelStatus("Downloading", download.Index)
	})

	downloads = append(downloads, download)
}

// Download Construction and Validation
func ConstructDownload(link string, name string, chunks int64, path string) *Download {
	download := &Download{}
	download.Link = link
	download.Chunks = chunks

	if len(name) == 0 {
		download.Name = GetDownloadFilename(download)
	} else {
		download.Name = name
	}

	download.Path = GetDownloadFilePath(path, download.Name)
	download.Size = GetDownloadSize(download)
	download.Parts = GetDownloadParts(download)
	download.PartNeedsResume = make(map[int64]bool)
	download.Offsets = map[int64]DownloadOffset{}
	download.DefValue, download.EndValue = GetPartValues(download)
	download.StartDate = time.Now().Format(time.DateTime)

	return download
}

func CanStart(download *Download) bool {
	if GetDownloadSize(download) == 0 {
		fmt.Println("size is zero, cant start download")
		return false
	}

	return true
}

func NeedsResume(download *Download) bool {
	for _, v := range download.PartNeedsResume {
		if v == true {
			return true
		}
	}

	return false
}

func GetValidatedChunksInput(chunks string) int64 {
	totalParts, err := strconv.ParseInt(chunks, 0, 64)
	if err != nil {
		fmt.Println(err)
	}

	if totalParts <= 0 {
		return 0
	} else {
		return totalParts
	}
}

// Download Managaments
func GetDownloadSize(download *Download) int64 {
	r, e := client.Head(download.Link)
	if e != nil {
		fmt.Println(e)
		return 0
	}

	header := r.Header.Get("Content-Length")
	length, err := strconv.ParseInt(header, 0, 64)
	if err != nil {
		fmt.Println(err)
	}

	return length
}

func GetDownloadParts(download *Download) map[int64]int64 {
	if download.Chunks == 0 {
		download.Chunks = 1
	}

	c := make(map[int64]int64)
	va := download.Size / download.Chunks
	rem := download.Size % download.Chunks

	var i int64
	for i = 0; i < download.Chunks; i++ {
		if i == download.Chunks-1 {
			c[i] = va + rem
			break
		}
		c[i] = va
	}

	return c
}

func GetPartValues(download *Download) (int64, int64) {
	defaultValue := download.Parts[0]
	endValue := download.Parts[download.Chunks-1]

	return defaultValue, endValue
}

func GetNewDownloadRangeHeaderValue(download *Download, index int64) string {
	getDownloadRangeMutex.Lock()
	downloadOffsets := DownloadOffset{}
	downloadOffsets.DownloadStartOffset = index * download.DefValue

	if index != download.Chunks-1 {
		downloadOffsets.DownloadEndOffset = (index+1)*download.DefValue - 1
	} else {
		downloadOffsets.DownloadEndOffset = (index * download.DefValue) + download.EndValue - 1
	}

	download.Offsets[index] = downloadOffsets

	byteRange := fmt.Sprintf("bytes=%d-%d", download.Offsets[index].DownloadStartOffset,
		download.Offsets[index].DownloadEndOffset)

	getDownloadRangeMutex.Unlock()
	return byteRange
}

func GetResumeRangeHeader(download *Download, i int64) string {
	updateDownloadFieldsMutex.Lock()
	defer updateDownloadFieldsMutex.Unlock()
	byteRange := fmt.Sprintf("bytes=%d-%d", download.Offsets[i].DownloadStartOffset,
		download.Offsets[i].DownloadEndOffset)

	return byteRange
}

func GetPartsContexts(chunks int64) (map[int64]context.Context, map[int64]context.CancelFunc) {
	contexts := make(map[int64]context.Context)
	cancels := make(map[int64]context.CancelFunc)

	var i int64
	for i = 0; i < chunks; i++ {
		ctx, cancelfunc := context.WithCancel(context.Background())
		contexts[i] = ctx
		cancels[i] = cancelfunc
	}

	return contexts, cancels
}

func InitializeContexts() {
	DownloadsContexts = []*DownloadContext{}

	for i := 0; i < len(downloads); i++ {
		DownloadsContexts = append(DownloadsContexts, nil)
	}
}
