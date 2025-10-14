package main

import(
	"github.com/BhavyaV29/Gator/internal/config"
	"github.com/BhavyaV29/Gator/handlers"
	"github.com/BhavyaV29/Gator/pkg/commands"
	"github.com/BhavyaV29/Gator/appstate"
	"fmt"
	"log"
	"os"

)



func main(){
	
	//read config file
	cfg,err:=config.Read()
	if err!=nil{
		log.Fatal(err)
	}

	//instance of State struct
	state:=&appstate.State{
		Cfg:&cfg,
	}
	//initialise Commands struct
	cmds:=commands.Commands{}

	//Register function for login
	cmds.Register("login",handlers.HandlerLogin)
		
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