package utils

import (
	"fmt"
	"os"
)

var Home = os.Getenv("HOME")
var BootFile = fmt.Sprintf("%s/.dotfiles/.config/cx/boot.sh", Home)
