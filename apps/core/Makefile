.PHONY: test clean all

api:
	 go build -o dist/api cmd/api/main.go  && with-logging api ./dist/api

queue:
	 go build -o dist/scheduler cmd/scheduler/main.go  && with-logging scheduler ./dist/scheduler
