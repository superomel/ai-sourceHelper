# Idea: Source Helper service

## Summary

source helper should run server and client. Written in go. server can run as a sytemd service. client is cli client. Communication with grpc protocol. Source helper client should open TUI in terminal and allow to select some configs. Configs can be stored as a path to some file on FS.

## Problem

Allow to orginize source files\scripts using one app.

## Desired Outcome

Allow me to specify source file
Allow me to select source file for current shell session
Allow me to apply ENV variables in source file for current shell session

## Constraints

- Decomosite idea to small tasks
- create test for tasks
- systemd services can run in docker and listen some port
- create documentaion How-To


## Open Questions

- Config for server and client

