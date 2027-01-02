package main

import "time"

type WebsiteChecker func(string) bool
type result struct {
	string
	bool 
}

func CheckWebsitesRace(wc WebsiteChecker, urls []string) map[string]bool {
	results := make(map[string]bool)
	//result and wc is shared from lexical scoping
	// url is new on each iter
	for _, url := range urls {
		go func() {
			results[url] = wc(url)
		}() //this is anon function first class
	} //wc will be implemented later
	time.Sleep(2 * time.Second)
	return results
}

func CheckWebsites(wc WebsiteChecker, urls []string) map[string]bool {
	results := make(map[string]bool)
	resultChannel := make(chan result)
	//result and wc is shared from lexical scoping
	// url is new on each iter
	for _, url := range urls {
		//in old go we need to pass url string in the anon function 
		go func() {
			resultChannel <- result{url, wc(url)}//do something here 
			//here call the wc and send the result 
		}()
	}

	for i := 0; i< len(urls); i++{
		r := <- resultChannel
		results[r.string] = r.bool
	}
	return results
}

//the () in the end is to run right after declaration
//in order to inject or pass function as value
//here we create another type to wrap

//chan result define built in type chan with its member type result containing fields 
// a channel of result 
// 
// instead of writing directly to the map 
// send result struct for each call to wc to resultChannel with send statement
// 
// resultChannel <- result{url, wc(url)}
// need to cover other method to ensure consistency other than mutex and also channel need another one like 
// circular buffer 