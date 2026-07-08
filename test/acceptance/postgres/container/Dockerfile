FROM golang:1.26-trixie as base
RUN apt update
RUN apt-get install -y libssl-dev unixodbc-dev unixodbc odbcinst odbc-postgresql

WORKDIR /usr/src/unixodbc


