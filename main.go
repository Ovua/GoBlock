package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

var selectedSite string
var sitesList *widget.List

func main() {
	ensureRoot()

	myApp := app.New()
	win := myApp.NewWindow("BlockSites")

	siteEntry := widget.NewEntry()
	siteEntry.SetPlaceHolder("Enter the site to block")

	sitesList = widget.NewList(
		func() int { return len(getBlockedSites()) },
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(i widget.ListItemID, obj fyne.CanvasObject) {
			obj.(*widget.Label).SetText(getBlockedSites()[i])
		},
	)

	blockButton := widget.NewButton("Block", func() {
		site := siteEntry.Text
		if site != "" {
			blockSite(site)
		}
	})

	unblockButton := widget.NewButton("Unblock", func() {
		if selectedSite != "" {
			unblockSite(selectedSite)
		}
	})

	if selectedSite == "" {
		unblockButton.Disable()
	}

	inputRow := container.New(layout.NewGridLayoutWithColumns(3),
		siteEntry,
		blockButton,
		unblockButton,
	)

	steps := container.NewVBox(
		widget.NewLabel("Steps:"),
		widget.NewLabel("1) Close the browser"),
		widget.NewLabel("2) Block / Unblock the site"),
		widget.NewLabel("3) Open the browser"),
		widget.NewLabel("The best way to block websites is to block them in duplicate. \nExample: www.google.com + google.com"),
	)

	contenSteps := container.New(layout.NewHBoxLayout(),
		container.NewVBox(
			inputRow,
			widget.NewLabelWithStyle("Blocked Sites:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.New(layout.NewGridWrapLayout(fyne.NewSize(800, 400)), sitesList),
		),
		steps,
	)

	sitesList.OnSelected = func(id widget.ListItemID) {
		selectedSite = getBlockedSites()[id]
		unblockButton.Disable()

		if selectedSite != "" {
			unblockButton.Enable()
		}
	}

	win.SetContent(contenSteps)
	win.Resize(fyne.NewSize(1000, 600))

	updateSitesList()
	win.ShowAndRun()
}

func ensureRoot() {
	currentUser, err := user.Current()
	if err != nil {
		fmt.Println("Error getting current user:", err)
		os.Exit(1)
	}

	if currentUser.Uid != "0" {
		fmt.Println("Relaunching with sudo...")
		cmd := exec.Command("sudo", os.Args[0])
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		err = cmd.Run()
		if err != nil {
			fmt.Println("Error relaunching with sudo:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
}

func blockSite(site string) {
	err := runAsRoot(fmt.Sprintf("echo '127.0.0.1 %s' >> /etc/hosts", site))
	if err != nil {
		fmt.Println("Error blocking the site:", err)
		return
	}

	err = runAsRoot(fmt.Sprintf("echo '::1 %s' >> /etc/hosts", site))
	if err != nil {
		fmt.Println("Error adding permanent rule for the site:", err)
		return
	}

	clearDNSCache()
	updateSitesList()
}

func unblockSite(site string) {
	content, err := os.ReadFile("/etc/hosts")
	if err != nil {
		fmt.Println("Error reading the hosts file:", err)
		return
	}

	var newContent string
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if !strings.Contains(line, site) {
			newContent += line + "\n"
		}
	}

	err = runAsRoot(fmt.Sprintf("echo '%s' > /etc/hosts", newContent))
	if err != nil {
		fmt.Println("Error writing to the hosts file:", err)
		return
	}

	clearDNSCache()
	updateSitesList()
}

func updateSitesList() {
	sitesList.Refresh()
}

func clearDNSCache() {
	err := runAsRoot("dscacheutil -flushcache")
	if err != nil {
		fmt.Println("Error clearing the DNS cache:", err)
		return
	}
	fmt.Println("DNS cache cleared successfully.")
}

func removeDuplicates(sites []string) []string {
	encountered := map[string]bool{}
	result := []string{}

	for _, site := range sites {
		if !encountered[site] {
			encountered[site] = true
			result = append(result, site)
		}
	}

	return result
}

func getBlockedSites() []string {
	content, err := os.ReadFile("/etc/hosts")
	if err != nil {
		fmt.Println("Error reading the hosts file:", err)
		return nil
	}

	lines := strings.Split(string(content), "\n")
	blockedSites := []string{}

	for _, line := range lines {
		if strings.Contains(line, "127.0.0.1") || strings.Contains(line, "::1") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				blockedSites = append(blockedSites, parts[1])
			}
		}
	}
	blockedSites = removeDuplicates(blockedSites)

	return blockedSites
}

func runAsRoot(cmd string) error {
	command := exec.Command("sh", "-c", cmd)
	output, err := command.CombinedOutput()
	if err != nil {
		fmt.Println(string(output))
		return err
	}
	return nil
}
