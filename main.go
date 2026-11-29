package main

import (
	"fmt"
	"os"

	"github.com/MiguelLTadeo/GithubUserActivity.git/internal"
)

func main() {

	if len(os.Args) >= 2 {
		events, err := internal.FetchGithubActivity(os.Args[1])

		if err != nil {
			fmt.Println(err.Error())
			return
		}

		for _, event := range events {
			phrase, err := internal.FormatActivityPhrase(event)
			if err != nil {
				fmt.Println(err)
				continue
			}
			fmt.Println(*phrase)
		}
	}
}
