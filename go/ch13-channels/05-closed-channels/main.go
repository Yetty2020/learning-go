package main

func countReports(numSentCh chan int) int {
	total := 0

	for {
		v, ok := <-numSentCh
		// v is the value that came out of the channel
		// ok is true when the channel is closed and this means that no value is coming in again

		if !ok{
			break
		} 


			total += v
			// add this batch's number of reports to the running total


		
	}
	return total
	
	
}

// don't touch below this line

func sendReports(numBatches int, ch chan int) {
	for i := 0; i < numBatches; i++ {
		numReports := i*23 + 32%17
		ch <- numReports
	}
	close(ch)
}
