package utils

import (
	"fmt"
	"github.com/AlecAivazis/survey/v2"
	"golang.design/x/clipboard"
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"os"
	"path"
)

// ~/.config/cx/config.yml

//name: cx
//dirs:
//  - name: dot
//    path: ~/.dotfiles/
//  - name: down
//    path: ~/Downloads/

type Dir struct {
	Name string `yaml:"name"`
	Path string `yaml:"path"`
}

type Config struct {
	Name string `yaml:"name"`
	Dirs []Dir  `yaml:"dirs"`
}

func ReadConfig() *Config {
	homedir := os.Getenv("HOME")
	filename := path.Join(homedir, ".config/cx/config.yml")
	file, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil
	}
	var config Config
	err = yaml.Unmarshal(file, &config)
	if err != nil {
		return nil
	}
	return &config
}

func BuildCommandList(dirs []Dir) {
	var names []string
	var selectedPath string
	for _, dir := range dirs {
		names = append(names, dir.Name)
	}
	// the answers will be written to this struct
	answers := struct {
		Module string `survey:"path"`
	}{}

	// the questions to ask
	var qs = []*survey.Question{
		{
			Name: "path",
			Prompt: &survey.Select{
				Message: "Choose a path:",
				Options: names,
				Default: names[0],
				Description: func(value string, index int) string {
					return dirs[index].Path
				},
			},
		},
	}

	// perform the questions
	err := survey.Ask(qs, &answers)
	if err != nil {
		fmt.Println(err.Error())
	}

	// find the selected path
	for _, dir := range dirs {
		if dir.Name == answers.Module {
			selectedPath = dir.Path
			break
		}
	}

	if selectedPath == "" {
		fmt.Println("💔 No path selected")
		return
	}

	command := fmt.Sprintf("cd %s", selectedPath)
	if err := clipboard.Init(); err != nil {
		fmt.Println("failed to initialize clipboard:", err)
		return
	}
	clipboard.Write(clipboard.FmtText, []byte(command))
	fmt.Println("✅ Copied to clipboard")
}
