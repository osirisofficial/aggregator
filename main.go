package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/osirisofficial/aggregator/internal"
	"github.com/osirisofficial/aggregator/internal/database"
)
import _ "github.com/lib/pq"

// login handler
func handlerLogin(s *state, cmd command) error {

	if len(cmd.arguments) == 0 {
		return errors.New(" the login handler expects a single argument, the username.")
	}

	if _, err := (*s).db.GetUser(context.Background(), sql.NullString{String: cmd.arguments[0], Valid: true}); err != nil {
		return errors.New(" user does not exist in database. ")
	}

	// set user in config file
	(*(*s).config).SetUser(cmd.arguments[0])
	fmt.Println("user has been set")

	return nil
}

// register handler
func handlerRegister(s *state, cmd command) error {
	//Ensure that a name was passed in the args.
	if len(cmd.arguments) < 1 {
		fmt.Println(cmd)
		return errors.New(" name for registering was not passed")
	}

	//Create a new user in the database. It should have access to
	//        the CreateUser query through the state -> db struct.
	_, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      sql.NullString{String: cmd.arguments[0], Valid: true},
	})

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	return nil

}

// reset handler
func handlerReset(s *state, cmd command) error {
	err := (*(*s).db).Reset(context.Background())
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("db has been reset")
	return nil
}

// users handler
func handlerUsers(s *state, cmd command) error {
	users, err := (*(*s).db).GetAllUsers(context.Background())

	if err != nil {
		return err
	}

	for _, user := range users {
		if user.Name.String == (*(*s).config).CurrentUserName {
			fmt.Println("* ", user.Name.String, " (current)")
		} else {
			fmt.Println("* ", user.Name.String)
		}
	}

	return nil
}

// addfeed handler
func handlerAddFeed(s *state, cmd command) error {

	if len(cmd.arguments) < 1 {
		return errors.New("addfeed expect feedname & feedurl")
	}

	if len(cmd.arguments) < 2 {
		return errors.New("addfeed expect feedurl")
	}

	user_id, _ := (*(*s).db).GetUser(context.Background(), sql.NullString{String: (*(*s).config).CurrentUserName, Valid: true})

	_, err := (*(*s).db).AddFeed(context.Background(), database.AddFeedParams{
		Name:   cmd.arguments[0],
		Url:    cmd.arguments[1],
		UserID: sql.NullInt32{Int32: user_id.ID, Valid: true},
	})

	if err != nil {
		return err
	}

	fmt.Println("feed has been added")

	return nil
}

// feeds handler
func handlerFeeds(s *state, cmd command) error {
	feeds, err := (*(*s).db).Feeds(context.Background())

	if err != nil {
		return err
	}

	for _, feed := range feeds {
		user_id := feed.UserID.Int32
		user, _ := (*(*s).db).GetUserById(context.Background(), user_id)
		fmt.Printf("feedname:%s ; url:%s ; created:%s", feed.Name, feed.Url, user.Name.String)
	}

	return nil
}

// function for fetch feeds
func fetchFeed(ctx context.Context, feedUrl string) (*RssFeed, error) {

	//forming request
	req, err := http.NewRequestWithContext(ctx, "GET", feedUrl, nil)

	if err != nil {
		return nil, errors.New(fmt.Sprintf("error while forming req : %s", err))
	}

	// making request
	client := &http.Client{}
	resp, respErr := client.Do(req)

	if respErr != nil {
		return nil, errors.New(fmt.Sprintf("error while getting resp : %s", respErr))
	}

	defer resp.Body.Close()

	//reading the body
	data, dataErr := io.ReadAll(resp.Body)
	//fmt.Println(data)

	if dataErr != nil {
		return nil, errors.New(fmt.Sprintf("error while reading body : %s", dataErr))
	}

	//converting to struct
	var rss RssFeed
	if err := xml.Unmarshal(data, &rss); err != nil {
		return nil, errors.New(fmt.Sprintf("error while unmarshalling body : %s", err))
	}

	fmt.Println(rss)

	return &rss, nil

}

func main() {
	//config
	config, _ := internal.Read()

	// database connection
	db, _ := sql.Open("postgres", config.DbUrl)

	// creating *database.queries to use created queries that are in form of method to
	dbQueries := database.New(db)

	// state with config instance
	s := state{
		db:     dbQueries,
		config: &config,
	}

	// commands
	cmds := commands{
		cmd_map: make(map[string]func(s *state, cmd command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("addfeed", handlerAddFeed)
	cmds.register("feeds", handlerFeeds)

	//arguments to cli
	args := os.Args
	argsLen := len(args)

	if argsLen < 2 {
		fmt.Println("not enough arguments were provided")
		os.Exit(1)
	}

	// command struct that represent current passed command & its arguments
	cmd := command{
		name:      args[1],
		arguments: args[2:],
	}

	/* test feedFetch
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	feed, err := fetchFeed(ctx, "https://www.wagslane.dev/index.xml")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(*feed)
	}*/

	// run the command
	runCmdErr := cmds.run(&s, cmd)

	if runCmdErr != nil {
		fmt.Println(runCmdErr)
	}
}
