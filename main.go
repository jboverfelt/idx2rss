package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/feeds"
	"github.com/russross/blackfriday/v2"
	"golang.org/x/net/html"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 5 {
		fmt.Println("usage: idx2rss [src dir] [url prefix] [feed title] [feed description]")
		os.Exit(1)
	}

	srcPath := os.Args[1]
	urlPrefix := os.Args[2]
	feedTitle := os.Args[3]
	feedDesc := os.Args[4]

	feed := &feeds.Feed{
		Title:       feedTitle,
		Link:        &feeds.Link{Href: urlPrefix},
		Description: feedDesc,
		Created:     time.Now(),
	}

	// read srcdir/index.html and parse html
	f, err := os.Open(filepath.Join(srcPath, "index.html"))
	check(err)
	defer f.Close()

	err = fillFeed(f, feed, srcPath, urlPrefix)
	check(err)

	err = feed.WriteRss(os.Stdout)
	check(err)
}

func fillFeed(r io.Reader, feed *feeds.Feed, srcPath, urlPrefix string) error {
	hr := html.NewTokenizer(r)
	var inMain bool
	var inPost bool
	var curDate string
	var curHref string
	for {
		curType := hr.Next()
		if curType == html.ErrorToken {
			if hr.Err() == io.EOF {
				break
			}

			return hr.Err()
		}

		curTok := hr.Token()
		if curTok.Type == html.StartTagToken && curTok.Data == "main" {
			inMain = true
		} else if inMain && curTok.Type == html.StartTagToken && curTok.Data == "a" {
			inPost = true
			for _, attr := range curTok.Attr {
				if attr.Key == "data-date" {
					curDate = attr.Val
				} else if attr.Key == "href" {
					curHref = attr.Val
				}
			}
		} else if inPost && curTok.Type == html.TextToken {
			// a post must have a link and a date
			// to be part of the feed
			if curDate == "" || curHref == "" {
				continue
			}

			mdHref := strings.TrimSuffix(curHref, filepath.Ext(curHref)) + ".md"
			postHTML, err := getPostHTML(filepath.Join(srcPath, mdHref))
			if err != nil {
				return err
			}

			curTs, err := time.Parse(time.RFC1123Z, curDate)
			if err != nil {
				return err
			}

			feed.Add(&feeds.Item{
				Title:       curTok.Data,
				Link:        &feeds.Link{Href: urlPrefix + curHref},
				Id:          urlPrefix + curHref,
				Description: postHTML,
				Created:     curTs,
			})
		} else if inMain && curTok.Type == html.EndTagToken && curTok.Data == "a" {
			inPost = false
			curDate = ""
			curHref = ""
		} else if inMain && curTok.Type == html.EndTagToken && curTok.Data == "main" {
			inMain = false
		}
	}

	return nil
}

func getPostHTML(postPath string) (string, error) {
	f, err := os.Open(postPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	md, err := ioutil.ReadAll(f)
	if err != nil {
		return "", err
	}

	return string(blackfriday.Run(md)), nil
}
