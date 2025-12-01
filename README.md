# channels_in_go

## What is a channel ? 
Channel is a communication medium for goroutines.

## Normal Syntax using channel
```
// Declare
ch := make(chan <data-type>)

// Insert
ch <- 1

// Get data which will wait until channel has the data
<-ch
```

# Types of channels

There are 2 types of channels -
1. unbuffered channel 
2. buffered channel

