package utils

import (
	"fmt"
	"github.com/AlecAivazis/survey/v2"
	"gopkg.in/yaml.v3"
	"os"
	"path"
)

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
	file, err := os.ReadFile(filename)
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
	// 确保目录存在
	bootDir := path.Dir(BootFile)
	if _, err := os.Stat(bootDir); os.IsNotExist(err) {
		err = os.MkdirAll(bootDir, 0755)
		if err != nil {
			fmt.Println("❌ Failed to create boot directory")
			return
		}
	}

	// 写入命令到文件
	err = os.WriteFile(BootFile, []byte(command), 0644)
	if err != nil {
		fmt.Println("❌ Failed to write command to boot file")
		return
	}
	fmt.Printf("✨ 已选择目录: %s\n", selectedPath)
}
