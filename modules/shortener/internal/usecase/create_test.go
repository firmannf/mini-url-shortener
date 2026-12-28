package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/entity"
)

type fakeCreator struct {
	taken  int // how many calls report a used code
	calls  int
	stored entity.Link
}

func (f *fakeCreator) Create(_ context.Context, link entity.Link) error {
	f.calls++
	if f.calls <= f.taken {
		return ErrCodeTaken
	}
	f.stored = link
	return nil
}

func allow(raw string) (string, error) { return raw, nil }

func TestCreateRetriesWhenACodeIsTaken(t *testing.T) {
	links := &fakeCreator{taken: 2}
	link, err := NewCreate(links, allow).Execute(t.Context(), "https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	if links.calls != 3 || links.stored != link || len(link.Code) != codeLength {
		t.Fatalf("calls = %d, stored = %+v, returned = %+v", links.calls, links.stored, link)
	}
}

func TestCreateGivesUpWhenNoCodeIsFree(t *testing.T) {
	_, err := NewCreate(&fakeCreator{taken: codeAttempts}, allow).Execute(t.Context(), "https://example.com", nil)
	if !errors.Is(err, ErrCodeTaken) {
		t.Fatalf("error = %v, want ErrCodeTaken", err)
	}
}

func TestCreateDoesNotStoreARefusedURL(t *testing.T) {
	links := &fakeCreator{}
	refuse := func(string) (string, error) { return "", errors.New("refused") }
	_, err := NewCreate(links, refuse).Execute(t.Context(), "http://localhost", nil)
	if !errors.Is(err, ErrUnsafeURL) || links.calls != 0 {
		t.Fatalf("error = %v, calls = %d", err, links.calls)
	}
}
