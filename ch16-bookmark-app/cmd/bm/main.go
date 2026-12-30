package main

// #region import
import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/bm/internal/bookmark"
	"example.com/bm/internal/checker"
	"example.com/bm/internal/store"
)

// #endregion

// #region add
func add(
	ctx context.Context, s bookmark.Store, args []string,
) error {
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	title := fs.String("title", "", "題名")
	url := fs.String("url", "", "URL")
	tags := fs.String("tags", "", "タグ（空白で区切る）")
	if err := fs.Parse(args); err != nil {
		return err
	}
	b, err := s.Add(ctx, bookmark.Bookmark{
		Title:     *title,
		URL:       *url,
		Tags:      strings.Fields(*tags),
		CreatedAt: time.Now(),
	})
	if err != nil {
		return err
	}
	fmt.Println("追加した番号:", b.ID)
	return nil
}

// #endregion

// #region listdelete
func list(ctx context.Context, s bookmark.Store) error {
	bookmarks, err := s.List(ctx)
	if err != nil {
		return err
	}
	for _, b := range bookmarks {
		fmt.Println(b.ID, b.Title, b.URL, b.Tags)
	}
	return nil
}

func remove(ctx context.Context, s bookmark.Store, args []string) error {
	if len(args) != 1 {
		return errors.New("使い方: delete 番号")
	}
	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("番号を読む: %w", err)
	}
	return s.Delete(ctx, id)
}

// #endregion

// #region check
func check(ctx context.Context, s bookmark.Store) error {
	list, err := s.List(ctx)
	if err != nil {
		return err
	}
	urls := make([]string, len(list))
	for i, b := range list {
		urls[i] = b.URL
	}
	for i, r := range checker.All(ctx, urls, 3) {
		if r.Err != nil {
			fmt.Println(list[i].ID, "失敗:", r.Err)
			continue
		}
		fmt.Println(list[i].ID, r.Status, urls[i])
	}
	return nil
}

// #endregion

// #region main
func run(ctx context.Context) error {
	name := flag.String("db", "bookmarks.db", "保存先")
	flag.Parse()
	s, err := store.OpenSQLite(ctx, *name)
	if err != nil {
		return err
	}
	defer s.Close()

	switch flag.Arg(0) {
	case "add":
		return add(ctx, s, flag.Args()[1:])
	case "list":
		return list(ctx, s)
	case "delete":
		return remove(ctx, s, flag.Args()[1:])
	case "check":
		return check(ctx, s)
	default:
		return errors.New("add・list・delete・check のどれか")
	}
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

// #endregion
