# the mocks of scrooge's Node and Asker, made by uber's mockgen: a node and
# an asker that are told what they will be asked and what they answer.
go tool mockgen -destination mocks/scrooge.go -package mocks \
	github.com/slayer-engine/scrith/maths/strategies/scrooge Node,Asker
