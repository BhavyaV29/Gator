package main

import(
	_ "github.com/lib/pq"
	"github.com/BhavyaV29/Gator/internal/config"
	"github.com/BhavyaV29/Gator/handlers"
	"github.com/BhavyaV29/Gator/pkg/commands"
	"github.com/BhavyaV29/Gator/appstate"
	"github.com/BhavyaV29/Gator/internal/database"
	"fmt"
	"log"
	"os"
	"database/sql"
	"errors"
	"context"

)


func middlewareLoggedIn(handler func(s *appstate.State, cmd commands.Command, user database.User) error) func(*appstate.State,commands.Command)error{
	return func(s *appstate.State,cmd commands.Command) error{
		if s.Cfg.CurrentUserName==""{
			return fmt.Errorf("current username not set")
		}
		userDB,err:=s.Db.GetUserByName(context.Background(),s.Cfg.CurrentUserName)
		if err!=nil{
			if errors.Is(err,sql.ErrNoRows){
				return fmt.Errorf("current username not set")
			}
			return fmt.Errorf("error getting current user: %w",err)
		}
		user:=database.User{
			ID:userDB.ID,
			CreatedAt:userDB.CreatedAt,
			UpdatedAt:userDB.UpdatedAt,
			Name: s.Cfg.CurrentUserName,
		}
		
		return handler(s,cmd,user)

	}	
}

func main(){
	
	//read config file
	cfg,err:=config.Read()
	if err!=nil{
		log.Fatal(err)
	}
	//load db
	dbURL:=cfg.DBURL
	db,err:=sql.Open("postgres",dbURL)
	if err!=nil{{
		log.Fatal(err)
	}}
	//create *database.Queries
	dbQueries:=database.New(db)
	//instance of State struct
	state:=&appstate.State{
		Cfg:&cfg,
		Db: dbQueries,
	}
	//initialise Commands struct
	cmds:=commands.Commands{}

	//Register function for login
	cmds.Register("login",handlers.HandlerLogin)
	cmds.Register("register",handlers.HandlerRegister)
	cmds.Register("reset",handlers.HandlerReset)
	cmds.Register("users",handlers.HandlerUsers)
	cmds.Register("agg",handlers.HandlerAgg)
	cmds.Register("addfeed",middlewareLoggedIn(handlers.HandlerAddFeed))
	cmds.Register("feeds",handlers.HandlerFeeds)
	cmds.Register("follow",middlewareLoggedIn(handlers.HandlerFollowFeed))
	cmds.Register("following",middlewareLoggedIn(handlers.HandlerFollowing))
	cmds.Register("unfollow",middlewareLoggedIn(handlers.HandlerUnfollow))
	cmds.Register("browse",middlewareLoggedIn(handlers.HandlerBrowse))
	//taking arguments from the command line
	args:=os.Args
	if len(args)<2{
		fmt.Fprintln(os.Stderr,"not enough arguments")
		os.Exit(1)
	}	
	name:=args[1]
	cmdArgs:=args[2:]
	
	//Runnning the Command
	cmd:=commands.Command{
		Name: name,
		Args: cmdArgs,
	}
	if err=cmds.Run(state,cmd);err!=nil{
		fmt.Fprintln(os.Stderr,err)
		os.Exit(1)
	}

	


}