package commands

import (
	"context"

	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type lexicalSaveAndGetter interface {
	SaveAndGet(ctx context.Context, item lexical.LexicalItem) (*lexical.LexicalItem, error)
}

func saveLexicalItem(ctx context.Context, repo ports.LexicalItemRepository, item lexical.LexicalItem) (lexical.LexicalItem, error) {
	if repoWithReturn, ok := repo.(lexicalSaveAndGetter); ok {
		saved, err := repoWithReturn.SaveAndGet(ctx, item)
		if err != nil {
			return lexical.LexicalItem{}, err
		}
		return *saved, nil
	}

	if err := repo.Save(ctx, item); err != nil {
		return lexical.LexicalItem{}, err
	}
	saved, err := repo.GetByText(ctx, item.Text)
	if err != nil {
		return item, nil
	}
	return *saved, nil
}
