
Conversation opened. 1 read message.

Skip to content
Using Gmail with screen readers
2 of 90
(no subject)
Inbox
Bruce Nicholson <brucenic12@gmail.com>
	
5:59 PM (50 minutes ago)
	
	
to me
package main

import "fmt"

func FishAndChips(n int) string {
    if n < 0 {
        return "error"
    }
    if n%2 == 0 && n%3 == 0 {
        return "fish and chips"
    }
    if n%2 == 0 {
        return "fish"
    }
    if n%3 == 0 {
        return "chips"
    }
    return "error"
}

func main() {
    fmt.Println(FishAndChips(4))
    fmt.Println(FishAndChips(9))
    fmt.Println(FishAndChips(6))
}




