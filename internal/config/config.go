package config

import(
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

)
const configFileName=".gatorconfig.json"
type Config struct{
	DBURL string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
} 

//helper func to get configfile path
func getConfigFilePath()(string,error){
	dir,err:=os.UserHomeDir()
	if err!=nil{
		return "",fmt.Errorf("home dir: %w",err)
	}
	filePath:=filepath.Join(dir,configFileName)
	return filePath,nil
}

//helper func to write config struct to json in file path
func write(cfg Config) error{
	byteFile,err:=json.Marshal(cfg)
	if err!=nil{
		return fmt.Errorf("marshal: %w",err)
	}
	path,err:=getConfigFilePath()
	if err!=nil{
		return fmt.Errorf("config path: %w",err)
	}
	if err:=os.WriteFile(path,byteFile,0o600);err!=nil{
		return fmt.Errorf("write file: %w",err)
	}
	return nil
}


//func to get the json file content in struct Config
func Read()(Config,error){
	var cfg Config
	path,err:=getConfigFilePath()
	if err!=nil{
		return Config{},fmt.Errorf("config path: %w",err)
	}
	fileJSON,err:=os.ReadFile(path)
	if err!=nil{
		return Config{},fmt.Errorf("real file: %w",err)
	}
	if err:=json.Unmarshal(fileJSON,&cfg);err!=nil{
		return Config{},fmt.Errorf("unmarshal: %w",err)
	}
	return cfg,nil
}

//func to Set username of the config file
func (cfg *Config) SetUser( user string ) error{
	cfg.CurrentUserName=user
	if err:=write(*cfg); err!=nil{
		return fmt.Errorf("write: %w",err)
	}
	return nil
}

