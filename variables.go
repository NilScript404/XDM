package main

import (
	"net/http"
	"os"
	"sync"

	"fyne.io/fyne/v2"
)

// fyne
var myApp fyne.App
var mainWindow fyne.Window
var addWindow fyne.Window
var informationWindow fyne.Window
var downloadListContainer *fyne.Container

// client, locks
var client = &http.Client{}
var partwg sync.WaitGroup
var stopDownloadwg sync.WaitGroup
var getDownloadRangeMutex sync.RWMutex
var updateDownloadFieldsMutex sync.RWMutex
var updateDownloadStateMutex sync.RWMutex

var link = `https://dl2.soft98.ir/soft/f/Free.Download.Manager.6.29.1.6392.x64.zip?1754682987`

// collections
var downloads []*Download
var downloadFile *os.File
var DownloadsContexts []*DownloadContext
