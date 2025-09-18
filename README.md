## Web AMI Client (Go)

A simple project written in Go to interact with Asterisk Web AMI (HTTP AMI).
The app sends actions like Login and Ping Asterisk over HTTP.

## Project Structure

webami-app/
│── main.go
│── actions/
│    └── actions.go

## Requirements

Go 1.18+ installed on your system
Asterisk with HTTP AMI enabled

## Enable HTTP AMI in Asterisk

1- Edit http.conf:
[general]
enabled = yes
bindaddr = 0.0.0.0
bindport = 8088
2- Edit manager.conf:

[general]
enabled = yes
webenabled = yes

[<username>]
secret = <password>
read = all
write = all

## Expected Responses

* Login
Response: Success
Message: Authentication accepted

* Ping
Response: Success
Ping: Pong
