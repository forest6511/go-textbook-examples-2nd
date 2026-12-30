package main

// #region interface
type Store interface {
	Add(b Bookmark) (Bookmark, error)
	Get(id int64) (Bookmark, error)
	List() ([]Bookmark, error)
}

// #endregion
