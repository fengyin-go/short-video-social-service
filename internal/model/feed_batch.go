package model

type FeedBatch struct {
	ID    string
	Items [][]byte
}

func CloneFeedItems(items [][]byte) [][]byte { return append([][]byte(nil), items...) }
