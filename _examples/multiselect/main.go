package main

// Originally from https://github.com/lazeratops/go-bucket/blob/master/multiple-selection/main.go
// https://liza.io/implementing-multiple-choice-selection-in-go-with-promptui/

import (
	"fmt"
	"log"

	"github.com/chzyer/readline"
	"github.com/manifoldco/promptui"
)

// noBell fix for Windows from https://github.com/manifoldco/promptui/issues/49#issuecomment-1012640880
type noBellStdout struct{}

func (n *noBellStdout) Write(p []byte) (int, error) {
	if len(p) == 1 && p[0] == readline.CharBell {
		return 0, nil
	}
	return readline.Stdout.Write(p)
}

func (n *noBellStdout) Close() error {
	return readline.Stdout.Close()
}

var NoBellStdout = &noBellStdout{}

type item struct {
	ID         string
	IsSelected bool
}

func main() {
	items := []*item{
		{
			ID: "Cat",
		},
		{
			ID: "Dog",
		},
		{
			ID: "Horse",
		},
		{
			ID: "Parrot",
		},
		{
			ID: "Zebra",
		},
	}
	selected, err := selectItems(0, items)
	if err != nil {
		log.Fatal(err)
	}

	// Print selected items
	fmt.Println("Selected:")
	for _, s := range selected {
		fmt.Println(s.ID)
	}
}

// selectItems() prompts user to select one or more items in the given slice
func selectItems(selectedPos int, allItems []*item) ([]*item, error) {
	// Always prepend a "Done" item to the slice if it doesn't
	// already exist.
	const doneID = "→ Done"
	if len(allItems) > 0 && allItems[0].ID != doneID {
		var items = []*item{
			{
				ID: doneID,
			},
		}

		allItems = append(items, allItems...)
	}

	// Define promptui template
	templates := &promptui.SelectTemplates{
		Label:    `{{if .IsSelected}}	✔ {{end}} {{ .ID }} - label`,
		Active:   "\U0001F955 {{if .IsSelected}}✔ {{end}}{{ .ID | cyan }}",
		Inactive: "{{if .IsSelected}}✔ {{end}}{{ .ID | cyan }}",
	}

	prompt := promptui.Select{
		Label:     "Item",
		Items:     allItems,
		Templates: templates,
		Size:      10,
		// Start the cursor at the currently selected index
		CursorPos:    selectedPos,
		HideSelected: true,
		Stdout:       NoBellStdout,
	}

	selectionIdx, _, err := prompt.Run()
	if err != nil {
		return nil, fmt.Errorf("prompt failed: %w", err)
	}

	chosenItem := allItems[selectionIdx]

	if chosenItem.ID != doneID {
		// If the user selected something other than "Done",
		// toggle selection on this item and run the function again.
		chosenItem.IsSelected = !chosenItem.IsSelected
		return selectItems(selectionIdx, allItems)
	}

	// If the user selected the "Done" item, return
	// all selected items.
	var selectedItems []*item
	for _, i := range allItems {
		if i.IsSelected {
			selectedItems = append(selectedItems, i)
		}
	}
	return selectedItems, nil
}
