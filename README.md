# fountain.go

A Go library for parsing and writing [Fountain](https://fountain.io/) screenplay files.

## Install

```
go get github.com/monokrome/fountain.go
```

## Usage

```go
package main

import (
	"os"
	"fmt"

	fountain "github.com/monokrome/fountain.go"
)

func main() {
	f, _ := os.Open("screenplay.fountain")
	defer f.Close()

	sp, _ := fountain.Parse(f)

	fmt.Println("Title:", sp.TitlePage["Title"])

	for _, name := range sp.Characters() {
		fmt.Println("Character:", name)
	}

	// Write it back out.
	out, _ := os.Create("output.fountain")
	defer out.Close()
	fountain.Write(sp, out)
}
```

Supports:
- scene headings
- action
- characters
- dialogue
- parentheticals
- dual dialogue
- transitions
- centered text
- lyrics
- sections
- synopses
- page breaks
- notes
- boneyard
- title pages
- emphasis markers

## API

```go
func Parse(r io.Reader) (*Screenplay, error)
func Write(sp *Screenplay, w io.Writer) error
```

`Screenplay` contains a flat `[]Element` list and an optional `TitlePage` map. The `Characters()` method returns deduplicated character names in order of first appearance.
