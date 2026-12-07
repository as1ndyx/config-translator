// Команда config-translator переводит учебный язык варианта №22 в JSON.
package main

import (
	"github.com/as1ndyx/config-translator/src/app"
	"os"
)

// main передаёт аргументы и потоки CLI и возвращает его код завершения.
func main() {
	os.Exit(app.Run(os.Args[1:], os.Stdin, os.Stderr))
}
