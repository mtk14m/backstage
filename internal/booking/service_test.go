package booking

import (
	"errors"
	"testing"
)

type failingStore struct {
	err error
}

func (s failingStore) Save(booking Booking) error {
	return s.err
}

type recordingStore struct {
	saved Booking
}

func (r *recordingStore) Save(saved Booking) error {
	r.saved = saved
	return nil
}

func TestBuySeatReturnsStorageError(t *testing.T) {
	storageErr := errors.New("storage unavailable")
	store := failingStore{err: storageErr}
	service := NewService(store)

	err := service.BuySeat("concert-1", "A12", "Alice")
	if !errors.Is(err, storageErr) {
		t.Fatalf("want to return error %v but got error %v", storageErr, err)
	}
}

func TestBuySeatSavesBooking(t *testing.T) {
	store := recordingStore{}
	service := NewService(&store)

	err := service.BuySeat("concert-1", "A12", "Alice")

	if err != nil {
		t.Fatalf("BuySeat return error %v", err)
	}

	if store.saved.ConcertID != "concert-1" {
		t.Errorf("Want concertID = 'concert-1' but got %q", store.saved.ConcertID)
	}

	if store.saved.SeatID != "A12" {
		t.Errorf("Want seatID = 'A12' but got %q", store.saved.SeatID)
	}

	if store.saved.UserID != "Alice" {
		t.Errorf("Want userID = 'Alice' but got %q", store.saved.UserID)
	}
}

func TestBuySeatRejectsMissingIDs(t *testing.T) {

	store := recordingStore{}
	service := NewService(&store)

	err := service.BuySeat("concert-1", "A12", "Alice")

	if err != nil {
		t.Fatalf("BuySeat return error %v", err)
	}
}
