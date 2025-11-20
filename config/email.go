package config

import "time"

// EmailServer is email server address
var EmailServer = "smtp.live.com"

// EmailPort is 465 by default
var EmailPort = 587

// EmailUsername is username
var EmailUsername = "email@ex.com"

// EmailPassword is password
var EmailPassword = "password"

// Constants for Email service
const (
	EmailTimeout = 10 * time.Second
	EmailMethod  = "email"
)
