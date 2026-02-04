package main

import "fmt"

func main() {
	fmt.Println("***********Booking Service Started***********")
	fmt.Println("********************************************")
	var movies []string = []string{"Inception", "Interstellar", "The Dark Knight"}
	var movieTicketMap map[string]uint = make(map[string]uint)
	movieTicketMap["Inception"] = 100
	movieTicketMap["Interstellar"] = 80
	movieTicketMap["The Dark Knight"] = 120
	for i := 0; i < len(movies); i++ {
		fmt.Println("Booking tickets for movie:", movies[i])
		numberOfTickets := movieTicketMap[movies[i]]
		fmt.Println("Number of tickets available:", numberOfTickets)
	}
	var movieSelection string
	fmt.Scanln(&movieSelection)
	fmt.Println("You have selected the movie:", movieSelection)
	var ticketsToBook uint
	fmt.Println("Enter number of tickets to book:")
	fmt.Scanln(&ticketsToBook)
	availableTickets := movieTicketMap[movieSelection]
	if ticketsToBook <= availableTickets {
		movieTicketMap[movieSelection] = availableTickets - ticketsToBook
		fmt.Println("Successfully booked", ticketsToBook, "tickets for", movieSelection)
	} else {
		fmt.Println("Sorry, only", availableTickets, "tickets are available for", movieSelection)
	}
	fmt.Println("Updated ticket availability:")
	for movie, tickets := range movieTicketMap {
		fmt.Println(movie, ":", tickets, "tickets available")
	}
	fmt.Println("***********Booking Service Ended***********")

}
