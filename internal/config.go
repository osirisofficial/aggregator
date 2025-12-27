package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

// func to get config file path
func getConfigFilePath() string {
	homeDir, err := os.UserHomeDir()
	if err == nil {
		return fmt.Sprintf("%s\\%s", homeDir, configFileName)
	}

	return ""
}

// func to read config file and return config struct instance
func Read() (Config, error) {
	// config file path
	configFileDir := getConfigFilePath()

	// open file
	file, errFile := os.Open(configFileDir)

	if errFile != nil {
		return Config{}, errors.New(fmt.Sprintf("file : %s", errFile))
	}

	// read file
	data, errRead := io.ReadAll(file)

	if errRead != nil {
		return Config{}, errors.New(fmt.Sprintf("fileRead : %s", errRead))
	}

	//convert json to struct
	var result Config
	errJson := json.Unmarshal(data, &result)

	if errJson != nil {
		return Config{}, errors.New(fmt.Sprintf("Json : %s", errJson))
	}

	return result, nil

}

// func to set current user to config
func (c *Config) SetUser(user string) error {
	// add user to struct
	(*c).CurrentUserName = user

	//convert struct to json
	data, err := json.Marshal(c) //[]byte, err

	if err != nil {
		return errors.New(fmt.Sprintf("json marshal : %s", err))
	}

	//open file
	file, errFile := os.OpenFile(getConfigFilePath(),
		os.O_WRONLY|os.O_TRUNC|os.O_CREATE,
		0644,
	) // open file in write mode

	if errFile != nil {
		return errors.New(fmt.Sprintf("file opening : %s", errFile))
	}

	//write byte to file , []byte represent json
	_, errWrite := file.Write(data)

	if errWrite != nil {
		return errors.New(fmt.Sprintf("file opening : %s", errWrite))
	}

	return nil
}
