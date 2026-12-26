package app

import (
	"context"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/ui/reader"
)

// read opens the article about the page showing, having it fetched first unless
// it is kept (FR-012).
func (a *App) read(ctx context.Context) {
	title := a.d.Desk.Article()
	if a.d.Stock.Library.Has(title) && a.open(title) {
		return
	}
	a.fetcher.Ask(ctx, title)
}

// tookArticle opens an article fetched if its page is still showing; one that
// could not be had is said there (FR-013).
func (a *App) tookArticle(ctx context.Context, f reader.Fetched) {
	got := a.fetcher.Took(f)
	if got == reader.Faulted {
		a.fault(f.Fault)
		return
	}
	if got == reader.Stale || a.view.kind != onPage || a.d.Desk.Article() != f.Title {
		return
	}
	if got == reader.Ready {
		a.open(f.Title)
	}
	a.draw(ctx)
}

// open shows the kept article titled title; false when it cannot be read.
func (a *App) open(title string) bool {
	kept, ok := a.d.Stock.Kept(title)
	if ok {
		a.view = view{kind: onArticle}
		a.article = reader.Article{Title: title, Reading: reading.Word(kept, a.d.Has)}
	}
	return ok
}

// tookPictures keeps a batch's pictures and draws again when one is on the
// page showing.
func (a *App) tookPictures(ctx context.Context, b reader.Batch) {
	if !a.pictures.Took(b) {
		return
	}
	if b.Fault != "" {
		a.fault(b.Fault)
		return
	}
	if a.view.kind == onArticle && a.article.Shows(b, a.view.page) {
		a.draw(ctx)
	}
}
