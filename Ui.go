package main

import (
	"fmt"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func InitializeMainWindow() fyne.Window {
	mainWindow = ConfigureMainWindow()
	mainWindowContainer := InitializeMainWindowContainer()

	mainWindow.SetContent(mainWindowContainer)
	mainWindow.SetOnClosed(func() {
		StopAllDownloadContexts()
		stopDownloadwg.Wait()
	})
	return mainWindow
}

func ConfigureMainWindow() fyne.Window {
	mainWindow := myApp.NewWindow("Box Layout")
	mainWindow.Resize(fyne.NewSize(1000, 400))

	return mainWindow
}

func ConfigureAddWindow() fyne.Window {
	addWindow = myApp.NewWindow("add")
	addWindow.Resize(fyne.NewSize(800, 200))

	return addWindow
}

func ConfigureinformationWindow() fyne.Window {
	informationWindow = myApp.NewWindow("Information")
	informationWindow.Resize(fyne.NewSize(800, 215))

	return informationWindow
}

func InitializeMainWindowContainer() *fyne.Container {
	topContainer := InitializeTopContainer()
	bottomContainer := InitializeBottomContainer()

	mainWindowContainer := container.NewBorder(topContainer, nil, nil, nil, bottomContainer)
	return mainWindowContainer
}

func InitializeTopContainer() *fyne.Container {
	addButton := widget.NewButton("Add", addWindowHandler)
	removeButton := widget.NewButton("remove", func() {})
	line := canvas.NewLine(color.White)

	buttonsContainer := container.New(layout.NewHBoxLayout(), addButton, removeButton)
	topContainer := container.New(layout.NewVBoxLayout(), buttonsContainer, line)

	return topContainer
}

func InitializeBottomContainer() *container.Scroll {
	downloadListContainer = InitializedownloadListContainer()
	LoadDBIntoDownloadContainer()

	bottomContainer := container.NewVScroll(downloadListContainer)
	return bottomContainer
}

func InitializedownloadListContainer() *fyne.Container {
	return container.New(layout.NewVBoxLayout())
}

func CreateInformationElement(data string, labelname string) *fyne.Container {
	label := widget.NewLabel(labelname)
	labelEntry := widget.NewEntry()
	labelEntry.Text = data

	labelContainer := container.New(layout.NewGridWrapLayout(fyne.NewSize(100, 36)), label)
	labelEntryContainer := container.New(layout.NewGridWrapLayout(fyne.NewSize(700, 36)), labelEntry)
	container := container.NewHBox(labelContainer, labelEntryContainer)

	return container
}

func InitializeInformationWindow(download *Download) {
	ConfigureinformationWindow()

	infoItems := []struct {
		Label string
		Value string
	}{
		{"Link", download.Link},
		{"Name", download.Name},
		{"Size (bytes)", strconv.FormatInt(download.Size, 10)},
		{"Chunks", strconv.FormatInt(download.Chunks, 10)},
		{"Location", download.Path},
		{"Start Date", download.StartDate},
		{"End Date", download.EndDate},
	}

	var contentObjects []fyne.CanvasObject

	for _, item := range infoItems {
		element := CreateInformationElement(item.Value, item.Label)
		contentObjects = append(contentObjects, element)
	}

	informationWindow.SetContent(container.NewVBox(contentObjects...))
}

func createFormRow(labelTitle string, w fyne.CanvasObject) *fyne.Container {
	label := widget.NewLabel(labelTitle)
	labelContainer := container.New(layout.NewGridWrapLayout(fyne.NewSize(100, 36)), label)
	return container.NewBorder(nil, nil, labelContainer, nil, w)
}

func InitializeAddWindow() {
	ConfigureAddWindow()
	var path string

	linkEntry := widget.NewEntry()
	nameEntry := widget.NewEntry()
	locationEntry := widget.NewEntry()
	chunksEntry := widget.NewEntry()
	chunksEntry.SetText("1")

	sizeLabel := CreateLabel("size:")
	statusLabel := CreateLabel("status:")
	chunksLabel := CreateLabel("chunks: 1")

	locationButton := widget.NewButton("Browse", func() {
		dialog.ShowFolderOpen(func(lu fyne.ListableURI, err error) {
			if err != nil || lu == nil {
				return
			}
			path = lu.Path()
			locationEntry.SetText(path)
		}, addWindow)
	})

	chunksEntry.OnChanged = func(text string) {
		chunksLabel.SetText("chunks: " + text)
	}

	checkButton := widget.NewButton("Check", func() {
		go CheckButtonHandler(linkEntry, sizeLabel, statusLabel)
	})

	startButton := widget.NewButton("Start", func() {
		StartButtonHandler(linkEntry, nameEntry, chunksEntry, path)
	})

	locationWidget := container.NewBorder(nil, nil, nil, locationButton, locationEntry)

	linkRow := createFormRow("Link", linkEntry)
	nameRow := createFormRow("Name", nameEntry)
	locationRow := createFormRow("Location", locationWidget)
	chunksRow := createFormRow("Chunks", chunksEntry)

	infoContainer := container.New(layout.NewGridLayout(3), sizeLabel, chunksLabel, statusLabel)

	buttonContainer := container.New(layout.NewGridLayout(2), checkButton, startButton)

	content := container.NewVBox(
		linkRow,
		nameRow,
		locationRow,
		chunksRow,
		infoContainer,
		widget.NewSeparator(),
		buttonContainer,
	)

	addWindow.SetContent(content)
}

func CheckButtonHandler(link *widget.Entry, size *widget.Label, status *widget.Label) {
	if len(link.Text) == 0 {
		pop := widget.NewPopUp(widget.NewLabel("Download Link Is Empty"), addWindow.Canvas())
		pop.ShowAtPosition(fyne.NewPos(320, 250))
	}

	d := &Download{Link: link.Text}
	downloadSize := GetDownloadSize(d)
	size.Text = "size: " + strconv.FormatInt(downloadSize, 10)

	if downloadSize < 1 {
		status.Text = "status: Not Ready!"
		pop := widget.NewPopUp(widget.NewLabel("Couldnt Retrieve Data, Check Your Internet Connection"), addWindow.Canvas())
		pop.ShowAtPosition(fyne.NewPos(220, 250))
	} else {
		status.Text = "status: Ready!"
	}

	fyne.Do(func() { size.Refresh() })
	fyne.Do(func() { status.Refresh() })
}

func FileDialogHandler(lu fyne.ListableURI, err error) {
	path := lu.Path()
	fmt.Println(path)
}

func addWindowHandler() {
	InitializeAddWindow()
	addWindow.Show()
}

func informationWindowHandler(download *Download) {
	InitializeInformationWindow(download)
	informationWindow.Show()
}

func StartButtonHandler(link *widget.Entry, name *widget.Entry, chunks *widget.Entry, path string) {
	c, err := strconv.ParseInt(chunks.Text, 10, 64)
	if err != nil || c < 1 {
		chunks.Text = "1"
		chunks.Refresh()
	}

	fyne.Do(func() {
		go AddDownload(link.Text, name.Text, chunks.Text, path)
	})
}

func LoadDBIntoDownloadContainer() {
	for _, v := range downloads {
		AddDownloadToDownloadContainer(v)
	}
}

func AddDownloadToDownloadContainer(download *Download) {
	filename := CreateLabel(download.Name)
	status := CreateLabel("")
	speed := CreateLabel("")

	prog := widget.NewProgressBar()
	pauseButton := widget.NewButton("pause", func() { RemoveDownloadContexts(int64(download.Index), download.Chunks) })
	resumeButton := widget.NewButton("resume", func() { ResumeButtonHandler(download) })
	informationButton := widget.NewButtonWithIcon("", theme.SettingsIcon(), func() { informationWindowHandler(download) })

	filenameGrid := container.New(layout.NewGridWrapLayout(fyne.NewSize(300, 30)), filename)

	statusGrid := container.New(layout.NewGridWrapLayout(fyne.NewSize(140, 30)), status)
	speedGrid := container.New(layout.NewGridWrapLayout(fyne.NewSize(80, 30)), speed)
	pauseButtonGrid := container.New(layout.NewGridWrapLayout(fyne.NewSize(60, 30)), pauseButton)
	resumeButtonGrid := container.New(layout.NewGridWrapLayout(fyne.NewSize(60, 30)), resumeButton)
	progGrid := container.New(layout.NewGridWrapLayout(fyne.NewSize(330, 30)), prog)
	informationGrid := container.New(layout.NewGridWrapLayout(fyne.NewSize(30, 30)), informationButton)

	elementContainer := container.NewHBox(pauseButtonGrid, resumeButtonGrid, filenameGrid, speedGrid, statusGrid, progGrid, informationGrid)
	downloadListContainer.Add(elementContainer)
	downloadListContainer.Refresh()
}

func SettingButtonHandler() {
}

func SetDownloadLabelSpeed(speed string, index int) {
	container, ok := downloadListContainer.Objects[index].(*fyne.Container)
	if ok {
		statusContainer, ok := container.Objects[3].(*fyne.Container)
		if ok {
			statusLabel, ok := statusContainer.Objects[0].(*widget.Label)
			if ok {
				statusLabel.Text = speed
				statusLabel.Refresh()
			}
		}
	}
}

func SetDownloadLabelStatus(status string, index int) {
	container, ok := downloadListContainer.Objects[index].(*fyne.Container)
	if ok {
		statusContainer, ok := container.Objects[4].(*fyne.Container)
		if ok {
			statusLabel, ok := statusContainer.Objects[0].(*widget.Label)
			if ok {
				statusLabel.Text = status
				statusLabel.Refresh()
			}
		}
	}
}

func StopAllDownloadContexts() {
	for i := 0; i < len(downloadListContainer.Objects); i++ {
		container, ok := downloadListContainer.Objects[i].(*fyne.Container)
		if ok {
			progContainer, ok := container.Objects[0].(*fyne.Container)
			if ok {
				btn, ok := progContainer.Objects[0].(*widget.Button)
				if ok {
					btn.OnTapped()
				}
			}
		}
	}

	fmt.Println("stopped everything!")
}

func ResumeButtonHandler(download *Download) {
	if download.IsFinished {
		fyne.Do(func() { UpdateProgressBarWithCustomValue(download.Index, 1.0) })
		return
	}
	go TryToResume(download)
}

func UpdateProgressBars(index int) {
	i := (float64(downloads[index].DownloadedSize) / float64(downloads[index].Size))

	container, ok := downloadListContainer.Objects[index].(*fyne.Container)
	if ok {
		progContainer, ok := container.Objects[5].(*fyne.Container)
		if ok {
			prog, ok := progContainer.Objects[0].(*widget.ProgressBar)
			if ok {
				fyne.Do(func() {
					prog.SetValue(i)
				})
			}
		}
	}
}

func UpdateProgressBarWithCustomValue(index int, value float64) {
	container, ok := downloadListContainer.Objects[index].(*fyne.Container)
	if ok {
		progContainer, ok := container.Objects[5].(*fyne.Container)
		if ok {
			prog, ok := progContainer.Objects[0].(*widget.ProgressBar)
			if ok {
				prog.SetValue(value)
			}
		}
	}
}

func SetupProgressBars() {
	for i, _ := range downloads {
		UpdateProgressBars(i)
	}
}

func UpdateDownloadsStatusLabels() {
	for i, d := range downloads {
		if d.IsPaused {
			SetDownloadLabelStatus("Paused", i)
		}

		if d.IsFinished {
			SetDownloadLabelStatus("Finished", i)
		}

		if d.IsFailed {
			SetDownloadLabelStatus("Failed", i)
		}
	}
}

func CreateLabel(name string) *widget.Label {
	label := widget.NewLabel(name)
	label.Truncation = fyne.TextTruncateEllipsis
	label.Alignment = fyne.TextAlignCenter

	return label
}
