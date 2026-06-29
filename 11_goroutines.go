package main

import (
	"fmt"
	"sync"
	"time"
)


type Message struct {
	chats []string
}

func goRoutineDemos(){
		ch := make(chan *Message, 2)
	wg := sync.WaitGroup{}
	wg.Add(2)

	go getEmptyFriendsList(ch, &wg)
	go getUserFriends(ch, &wg)


	wg.Wait()
	close(ch)


	for msg := range ch {
		fmt.Println(msg)
	}


}

func getUserFriends(ch chan<- *Message, wg *sync.WaitGroup){
	time.Sleep(time.Second * 2)
	msg := Message{[]string{"John", "Jane", "Jim", "Jill"}}
	ch <- &msg
	wg.Done()
}


func getEmptyFriendsList(ch chan<- *Message, wg *sync.WaitGroup) {
	// sleeps for 2 seconds to simulate the time taken to get the empty list.
	time.Sleep(time.Second * 2)
	msg := Message{make([]string, 0)}
	ch <- &msg
	wg.Done()
}