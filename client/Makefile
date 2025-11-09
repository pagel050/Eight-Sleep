CC = gcc
CFLAGS = -Wall -O2
LIBS = -lcurl -lssl -lcrypto

all: client

client: main.o
	$(CC) $(CFLAGS) -o client main.o $(LIBS)

main.o: main.c
	$(CC) $(CFLAGS) -c main.c

clean:
	rm -f client *.o

