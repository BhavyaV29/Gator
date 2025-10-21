package rss

import(
	"net/http"
	"fmt"
	"encoding/xml"
	"html"
	"context"
	"io"

)

type RSSFeed struct{
	Channel struct {
		Title 		string 		`xml:"title"`
		Link 		string 		`xml:"link"`
		Description string 		`xml:"description"`
		Item  		[]RSSItem	`xml:"item"`
	}`xml:"channel"`
}
type RSSItem struct{
	Title 		string 	`xml:"title"`
	Link 		string 	`xml:"link"`
	Description string 	`xml:"description"`
	PubDate 	string 	`xml:"pubDate"`
}

func FetchFeed(ctx context.Context,feedURL string)(*RSSFeed,error){
	req,err:=http.NewRequestWithContext(ctx,"GET",feedURL,nil)
	if err!=nil{
		return nil,fmt.Errorf("error making the http request")
	}
	req.Header.Set("User-Agent","gator")

	resp,err:=http.DefaultClient.Do(req)
	if err!=nil{
		return nil,fmt.Errorf("error sending http request and getting response by client")
	}
	defer resp.Body.Close()
	byteBody,err:=io.ReadAll(resp.Body)
	if err!=nil{
		return nil,fmt.Errorf("error reading response body")
	}
	feed:=RSSFeed{}
	if err=xml.Unmarshal(byteBody,&feed);err!=nil{
		return nil,fmt.Errorf("error unmarshaling xml")
	}
	feed.Channel.Title=html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description=html.UnescapeString(feed.Channel.Description)
	for index,rssItem:= range feed.Channel.Item{
		feed.Channel.Item[index].Title=html.UnescapeString(rssItem.Title)
		feed.Channel.Item[index].Description=html.UnescapeString(rssItem.Description)

	}
	return &feed,nil
	

}