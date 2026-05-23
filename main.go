package main

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"sgpdroid/gosgp"
)

const (
	minLength     = 4
	maxLength     = 24
	defaultLength = 12
)

func main() {
	a := app.NewWithID("io.github.justdan96.sgpdroid")
	a.Settings().SetTheme(NewScaledTheme())
	w := a.NewWindow("SGPdroid")
	w.Resize(fyne.NewSize(460, 420))

	prefs := a.Preferences()
	passwordLength := prefs.IntWithFallback("passwordLength", defaultLength)
	if passwordLength < minLength || passwordLength > maxLength {
		passwordLength = defaultLength
	}
	useSHA := prefs.BoolWithFallback("useSHA", false)

	masterEntry := widget.NewPasswordEntry()
	masterEntry.SetPlaceHolder("Enter Master Password")

	domainEntry := widget.NewEntry()
	domainEntry.SetPlaceHolder("Enter Domain / URL")

	passwordEntry := widget.NewEntry()
	passwordEntry.Disable()
	passwordEntry.Wrapping = fyne.TextWrapOff

	lengthLabel := widget.NewLabel(strconv.Itoa(passwordLength))
	setPasswordLength := func(length int) {
		if length < minLength {
			length = minLength
		}
		if length > maxLength {
			length = maxLength
		}
		passwordLength = length
		lengthLabel.SetText(strconv.Itoa(passwordLength))
		prefs.SetInt("passwordLength", passwordLength)
	}

	minusButton := widget.NewButton("-", func() {
		setPasswordLength(passwordLength - 1)
	})
	plusButton := widget.NewButton("+", func() {
		setPasswordLength(passwordLength + 1)
	})

	algoGroup := widget.NewSelect([]string{"MD5", "SHA512"}, func(value string) {
		useSHA = value == "SHA512"
		prefs.SetBool("useSHA", useSHA)
	})
	if useSHA {
		algoGroup.SetSelected("SHA512")
	} else {
		algoGroup.SetSelected("MD5")
	}

	statusLabel := widget.NewLabel("")
	statusLabel.Wrapping = fyne.TextWrapWord

	copyButton := widget.NewButton("Copy", func() {
		fyne.CurrentApp().Clipboard().SetContent(passwordEntry.Text)
	})
	copyButton.Disable()

	generate := func() {
		statusLabel.SetText("")
		master := strings.TrimSpace(masterEntry.Text)
		domain := strings.TrimSpace(domainEntry.Text)
		if master == "" || domain == "" {
			statusLabel.SetText("Master Password and Domain / URL are required.")
			passwordEntry.SetText("")
			copyButton.Disable()
			return
		}

		out := make([]byte, passwordLength)
		var hasher gosgp.SGP = gosgp.NewMd5Hasher()
		if useSHA {
			hasher = gosgp.NewSha512Hasher()
		}

		if err := gosgp.SupergenPass(out, hasher, []byte(master), []byte(domain)); err != nil {
			statusLabel.SetText(fmt.Sprintf("Unable to generate password: %v", err))
			passwordEntry.SetText("")
			copyButton.Disable()
			return
		}

		passwordEntry.SetText(string(out))
		copyButton.Enable()
	}

	generateButton := widget.NewButton("Generate", generate)
	masterEntry.OnSubmitted = func(_ string) { generate() }
	domainEntry.OnSubmitted = func(_ string) { generate() }

	content := container.NewVBox(
		widget.NewLabelWithStyle("SGPDroid", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		masterEntry,
		container.NewHBox(minusButton, lengthLabel, plusButton, layout.NewSpacer(), algoGroup),
		domainEntry,
		generateButton,
		widget.NewLabel("Generated Password"),
		container.NewBorder(nil, nil, nil, copyButton, passwordEntry),
		statusLabel,
	)

	w.SetContent(content)
	w.ShowAndRun()
}
