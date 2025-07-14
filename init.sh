#!/bin/bash
# Initialization script 
# This script is used to initialize the environment for the application








rm -rf go.mod 
rm -rf go.sum

go mod init mediaConvert-go
go mod tidy