package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	//"time"
	"path/filepath"
	"github.com/chzyer/readline"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

type Tab struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

func printUsageAndExit() {
	fmt.Printf("Usage: %s [options]\n", filepath.Base(os.Args[0]))
	fmt.Println("Options:")
	flag.PrintDefaults()

	os.Exit(1)
}

func main() {
	var port int
	var listTabs bool
	var tabId string
	flag.IntVar(&port, "port", 9222, "port chrome listen to listen on")
	flag.BoolVar(&listTabs, "list-tabs", false, "list tabs")
	flag.StringVar(&tabId, "tab-id", "", "chrome tab id")
	flag.Parse()

	chromeURL := fmt.Sprintf("http://localhost:%d", port)

	if listTabs {
		resp, err := http.Get(chromeURL + "/json")
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()

		var tabs []Tab
		if err := json.NewDecoder(resp.Body).Decode(&tabs); err != nil {
			log.Fatal(err)
		}

		for i, tab := range tabs {
			fmt.Printf("%d. [%s] %s\n   URL: %s\n   ID: %s\n\n", i+1, tab.Type, tab.Title, tab.URL, tab.ID)
		}
		os.Exit(0)
	}

	if tabId == "" {
		printUsageAndExit()
	}

	jsRepl(port, tabId)
}

func jsRepl(port int, tabId string) {
	//ws://localhost:9222/devtools/page/:id
	websocketURL := fmt.Sprintf("ws://localhost:%d/devtools/page/%s", port, tabId)

	fmt.Println("Websocket URL: ", websocketURL)

	// create allocator context for use with creating a browser context later
	allocatorContext, _ := chromedp.NewRemoteAllocator(context.Background(), websocketURL)
	// defer cancel()

	// build context options
	// var opts []chromedp.ContextOption
	// if verbose {
	// 	opts = append(opts, chromedp.WithDebugf(log.Printf))
	// }


	// create context
	// Use WithTargetID to attach to existing tab instead of creating new one
	ctx, cancel := chromedp.NewContext(allocatorContext,
		chromedp.WithTargetID(target.ID(tabId)),
	)
	defer cancel()

	// targets, _ := chromedp.Targets(ctx)

	// fmt.Println("Targets: ", targets[1])

	// Listen for console messages
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		if ev, ok := ev.(*runtime.EventConsoleAPICalled); ok {
			for _, arg := range ev.Args {
				fmt.Printf("[%s] %s\n", ev.Type, arg.Value)
			}
		}
	})

	rl, err := readline.New("> ")
	if err != nil {
		panic(err)
	}
	defer rl.Close()

	for {
		input, err := rl.Readline()
		if err != nil { // io.EOF
			break
		}
		println(input)
		if input == "exit" || input == "quit" {
			break
		}

		var res string
		err = chromedp.Run(ctx,
			chromedp.Evaluate(`JSON.stringify(`+input+`, null, 2)`, &res),
		)
		if err != nil {
			log.Printf("error: %v", err)
			continue
		}
		fmt.Println(res)
	}
}
