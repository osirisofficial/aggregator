package main

import (
	"errors"

	"github.com/osirisofficial/aggregator/internal"
	"github.com/osirisofficial/aggregator/internal/database"
)

type RssFeed struct {
	Channel struct {
		Title       string     `xml:"title"`
		Link        string     `xml:"link"`
		Description string     `xml:"description"`
		Item        []FeedItem `xml:"item"`
	} `xml:"channel"`
}

type FeedItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type state struct {
	db     *database.Queries
	config *internal.Config
}

type command struct {
	name      string
	arguments []string
}

type commands struct {
	cmd_map map[string]func(s *state, cmd command) error
}

// method to run func associated to command
func (c *commands) run(s *state, cmd command) error {
	cmdName := cmd.name

	cmdFunc, ok := (*c).cmd_map[cmdName]

	if !ok {
		return errors.New("command invalid ")
	}

	err := cmdFunc(s, cmd)

	return err
}

// method to register new command and its function in map
func (c *commands) register(name string, assoc_func func(s *state, cmd command) error) error {
	if name == "" || assoc_func == nil {
		return errors.New("both parameter are mandatory")
	}

	(*c).cmd_map[name] = assoc_func

	return nil
}
