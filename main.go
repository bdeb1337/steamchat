// Command steamchat is Steam chat in a native window with a tray icon,
// native notifications and voice chat.
package main

import (
	"log"

	"github.com/bdeb1337/steamchat/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
