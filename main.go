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

)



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
	cmds.Register("addfeed",handlers.HandlerAddFeed)
	cmds.Register("feeds",handlers.HandlerFeeds)
	cmds.Register("follow",handlers.HandlerFollowFeed)
	cmds.Register("following",handlers.HandlerFollowing)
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