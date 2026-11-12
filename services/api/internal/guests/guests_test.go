package guests_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/guests"
)

const (
	slug   = "wedding-2026"
	device = "device-token-0123456789"
)

type fakeEvents struct {
	byslug map[string]events.Event
	status events.PublicStatus
}

func (f *fakeEvents) Resolve(_ context.Context, s string) (events.Event, error) {
	e, ok := f.byslug[s]
	if !ok {
		return events.Event{}, apperr.New(apperr.NotFound, "event not found")
	}
	return e, nil
}

func (f *fakeEvents) GuestStatus(events.Event) events.PublicStatus { return f.status }

type fakeEnts struct{}

func (fakeEnts) Entitlements(context.Context, string) (accounts.Entitlements, error) {
	return accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5}, nil
}

type env struct {
	svc  *guests.Service
	repo guests.Repo
	evs  *fakeEvents
	now  time.Time
}

func newEnv(t *testing.T, pin string) *env {
	t.Helper()
	e := events.Event{ID: "ev1", TenantID: "t1", Slug: slug}
	if pin != "" {
		h, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.MinCost)
		if err != nil {
			t.Fatal(err)
		}
		e.PinHash = string(h)
	}
	v := &env{
		repo: guests.NewMemoryRepo(),
		evs:  &fakeEvents{byslug: map[string]events.Event{slug: e}, status: events.PublicOpen},
		now:  time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC),
	}
	v.svc = guests.New(v.repo, v.evs, fakeEnts{}, func() time.Time { return v.now })
	return v
}

func (v *env) start(dev, ip, pin string) (guests.Session, guests.Allowance, error) {
	return v.svc.Start(context.Background(), slug, guests.StartInput{DeviceToken: dev, IP: ip, Pin: pin, DisplayName: "Asha"})
}

func wantCode(t *testing.T, err error, want apperr.Code) {
	t.Helper()
	if got := apperr.CodeOf(err); got != want {
		t.Fatalf("error code = %q (err %v), want %q", got, err, want)
	}
}

func TestStartCreatesSessionAndReturnsAllowance(t *testing.T) {
	v := newEnv(t, "")
	s1, al, err := v.start(device, "1.1.1.1", "")
	if err != nil {
		t.Fatal(err)
	}
	if s1.ID == "" || s1.EventID != "ev1" || s1.TenantID != "t1" || s1.DisplayName != "Asha" {
		t.Fatalf("session = %+v", s1)
	}
	if al.PhotosLeft != 20 || al.VideosLeft != 5 {
		t.Fatalf("allowance = %+v, want 20/5", al)
	}
	v.now = v.now.Add(time.Hour)
	s2, _, err := v.start(device, "1.1.1.1", "")
	if err != nil {
		t.Fatal(err)
	}
	if s2.ID != s1.ID {
		t.Errorf("second Start ID %q, want %q", s2.ID, s1.ID)
	}
	if !s2.LastSeenAt.Equal(v.now) {
		t.Errorf("LastSeenAt = %v, want %v", s2.LastSeenAt, v.now)
	}
}

func TestStartRejectsBadDeviceToken(t *testing.T) {
	for name, tok := range map[string]string{"missing": "", "short": "123456789012345"} {
		t.Run(name, func(t *testing.T) {
			_, _, err := newEnv(t, "").start(tok, "1.1.1.1", "")
			wantCode(t, err, apperr.InvalidRequest)
		})
	}
}

func TestStartMapsEventStatusToErrors(t *testing.T) {
	cases := map[events.PublicStatus]apperr.Code{
		events.PublicNotOpen:  apperr.WindowNotOpen,
		events.PublicClosed:   apperr.WindowClosed,
		events.PublicExpired:  apperr.EventExpired,
		events.PublicDisabled: apperr.EventDisabled,
	}
	for st, code := range cases {
		t.Run(string(st), func(t *testing.T) {
			v := newEnv(t, "")
			v.evs.status = st
			_, _, err := v.start(device, "1.1.1.1", "")
			wantCode(t, err, code)
		})
	}
	t.Run("unknown slug", func(t *testing.T) {
		v := newEnv(t, "")
		_, _, err := v.svc.Start(context.Background(), "nope", guests.StartInput{DeviceToken: device, IP: "1.1.1.1"})
		wantCode(t, err, apperr.NotFound)
	})
}

func TestStartChecksPin(t *testing.T) {
	v := newEnv(t, "1234")
	_, _, err := v.start(device, "1.1.1.1", "")
	wantCode(t, err, apperr.PinRequired)
	_, _, err = v.start(device, "1.1.1.1", "9999")
	wantCode(t, err, apperr.PinInvalid)
	s, _, err := v.start(device, "1.1.1.1", "1234")
	if err != nil || s.ID == "" {
		t.Fatalf("correct PIN: %+v %v", s, err)
	}
}

func TestPinLockoutPerDevice(t *testing.T) {
	v := newEnv(t, "1234")
	for i := 1; i <= 4; i++ {
		_, _, err := v.start(device, "1.1.1.1", "0000")
		wantCode(t, err, apperr.PinInvalid)
	}
	_, _, err := v.start(device, "1.1.1.1", "0000")
	wantCode(t, err, apperr.PinLocked)

	v.now = v.now.Add(14 * time.Minute)
	_, _, err = v.start(device, "1.1.1.1", "1234")
	wantCode(t, err, apperr.PinLocked)

	v.now = v.now.Add(2 * time.Minute) // 16 minutes after the lock
	if _, _, err = v.start(device, "1.1.1.1", "1234"); err != nil {
		t.Fatalf("after lockout: %v", err)
	}
}

func devN(i int) string { return fmt.Sprintf("device-token-%014d", i) }

// wrongTries makes n wrong-PIN attempts, each from a fresh device on ip, starting at device number from.
func (v *env) wrongTries(t *testing.T, ip string, from, n int) {
	t.Helper()
	for i := from; i < from+n; i++ {
		if _, _, err := v.start(devN(i), ip, "0000"); apperr.CodeOf(err) != apperr.PinInvalid && apperr.CodeOf(err) != apperr.PinLocked {
			t.Fatalf("wrong try %d: %v", i, err)
		}
	}
}

func TestOneDeviceLocksOnlyItself(t *testing.T) {
	v := newEnv(t, "1234")
	for i := 1; i <= 4; i++ {
		_, _, err := v.start(devN(1), "2.2.2.2", "0000")
		wantCode(t, err, apperr.PinInvalid)
	}
	_, _, err := v.start(devN(1), "2.2.2.2", "0000")
	wantCode(t, err, apperr.PinLocked)
	_, _, err = v.start(devN(1), "2.2.2.2", "1234")
	wantCode(t, err, apperr.PinLocked)

	if s, _, err := v.start(devN(2), "2.2.2.2", "1234"); err != nil || s.ID == "" {
		t.Fatalf("device B on same IP with correct PIN: %+v %v", s, err)
	}
}

func TestIPLocksAfterTwentyWrongPins(t *testing.T) {
	v := newEnv(t, "1234")
	for d := 0; d < 4; d++ {
		for i := 0; i < 5; i++ {
			v.start(devN(d*10+1), "2.2.2.2", "0000")
		}
	}
	_, _, err := v.start(devN(99), "2.2.2.2", "1234")
	wantCode(t, err, apperr.PinLocked)
	if _, _, err = v.start(devN(98), "3.3.3.3", "1234"); err != nil {
		t.Fatalf("other IP: %v", err)
	}
	v.now = v.now.Add(16 * time.Minute)
	if _, _, err = v.start(devN(99), "2.2.2.2", "1234"); err != nil {
		t.Fatalf("after IP lockout: %v", err)
	}
}

func TestIPLockIsPerEvent(t *testing.T) {
	v := newEnv(t, "1234")
	h, _ := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.MinCost)
	v.evs.byslug["other-event"] = events.Event{ID: "ev2", TenantID: "t1", Slug: "other-event", PinHash: string(h)}
	for i := 1; i <= 20; i++ {
		v.start(devN(i), "2.2.2.2", "0000")
	}
	_, _, err := v.start(devN(99), "2.2.2.2", "1234")
	wantCode(t, err, apperr.PinLocked)
	_, _, err = v.svc.Start(context.Background(), "other-event", guests.StartInput{DeviceToken: devN(99), IP: "2.2.2.2", Pin: "1234"})
	if err != nil {
		t.Fatalf("event Y from the IP locked for X: %v", err)
	}
}

func TestAllowanceReflectsCounts(t *testing.T) {
	v := newEnv(t, "")
	if _, _, err := v.start(device, "1.1.1.1", ""); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := v.repo.IncrementCounts(ctx, "ev1", device, 18, 5); err != nil {
		t.Fatal(err)
	}
	_, al, err := v.start(device, "1.1.1.1", "")
	if err != nil {
		t.Fatal(err)
	}
	if al.PhotosLeft != 2 || al.VideosLeft != 0 {
		t.Fatalf("allowance = %+v, want 2/0", al)
	}
	if err := v.repo.IncrementCounts(ctx, "ev1", device, 5, 3); err != nil {
		t.Fatal(err)
	}
	_, al, _ = v.start(device, "1.1.1.1", "")
	if al.PhotosLeft != 0 || al.VideosLeft != 0 {
		t.Fatalf("over-limit allowance = %+v, want floored 0/0", al)
	}
}

func TestDisplayNameTooLong(t *testing.T) {
	v := newEnv(t, "")
	in := guests.StartInput{DeviceToken: device, IP: "1.1.1.1", DisplayName: strings.Repeat("é", 61)}
	_, _, err := v.svc.Start(context.Background(), slug, in)
	wantCode(t, err, apperr.InvalidRequest)
	in.DisplayName = strings.Repeat("é", 60)
	if _, _, err = v.svc.Start(context.Background(), slug, in); err != nil {
		t.Fatalf("60 runes: %v", err)
	}
}

func TestAllowanceForUploads(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	ents := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5}
	if _, _, err := v.svc.Allowance(ctx, "ev1", device, ents); err == nil {
		t.Fatal("no session: want NotFound, got nil")
	} else {
		wantCode(t, err, apperr.NotFound)
	}
	started, _, err := v.start(device, "1.1.1.1", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := v.repo.IncrementCounts(ctx, "ev1", device, 3, 1); err != nil {
		t.Fatal(err)
	}
	s, al, err := v.svc.Allowance(ctx, "ev1", device, ents)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != started.ID || al.PhotosLeft != 17 || al.VideosLeft != 4 {
		t.Fatalf("session %+v allowance %+v, want same session and 17/4", s, al)
	}
}

func TestCorrectPinClearsDeviceFailures(t *testing.T) {
	v := newEnv(t, "1234")
	// Each attempt uses its own IP so only the device key accumulates failures.
	n := 0
	try := func(pin string) error {
		n++
		_, _, err := v.start(device, fmt.Sprintf("10.0.0.%d", n), pin)
		return err
	}
	for i := 0; i < 4; i++ {
		wantCode(t, try("0000"), apperr.PinInvalid)
	}
	if err := try("1234"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		wantCode(t, try("0000"), apperr.PinInvalid)
	}
}

func TestWrongPinReportsAttemptsLeftThenLocks(t *testing.T) {
	v := newEnv(t, "1234")
	for _, want := range []int{4, 3, 2, 1} {
		_, _, err := v.start(device, "1.1.1.1", "0000")
		wantCode(t, err, apperr.PinInvalid)
		got, ok := apperr.AttemptsLeftOf(err) // seam gap: apperr has no extra fields yet
		if !ok || got != want {
			t.Fatalf("attempts left = %d (present %v), want %d", got, ok, want)
		}
	}
	_, _, err := v.start(device, "1.1.1.1", "0000")
	wantCode(t, err, apperr.PinLocked)
	if _, ok := apperr.AttemptsLeftOf(err); ok {
		t.Fatalf("pin_locked must not carry attempts left")
	}
}

func TestWrongPinAttemptsLeftIsTighterOfDeviceAndIPBudget(t *testing.T) {
	v := newEnv(t, "1234")
	// 18 IP failures from devices that each stay under their own limit.
	for i := 1; i <= 18; i++ {
		_, _, err := v.start(devN(i/4+1), "2.2.2.2", "0000")
		_ = err
	}
	_, _, err := v.start(devN(100), "2.2.2.2", "0000")
	wantCode(t, err, apperr.PinInvalid)
	if got, ok := apperr.AttemptsLeftOf(err); !ok || got != 1 {
		t.Fatalf("attempts left = %d (present %v), want 1 (IP budget)", got, ok)
	}
	// Fresh IP: the device budget is the tighter one.
	_, _, err = v.start(devN(101), "4.4.4.4", "0000")
	if got, ok := apperr.AttemptsLeftOf(err); !ok || got != 4 {
		t.Fatalf("attempts left = %d (present %v), want 4 (device budget)", got, ok)
	}
}

func TestConcurrentWrongPinBurstFromOneIPGetsAtMostTwentyGuesses(t *testing.T) {
	v := newEnv(t, "1234")
	const callers = 50
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	var mu sync.Mutex
	notLocked := 0
	locked := 0
	ready.Add(callers)
	done.Add(callers)
	for i := 0; i < callers; i++ {
		go func(i int) {
			defer done.Done()
			ready.Done()
			<-start
			_, _, err := v.start(devN(i), "9.9.9.9", "0000")
			mu.Lock()
			defer mu.Unlock()
			if apperr.CodeOf(err) == apperr.PinLocked {
				locked++
			} else {
				notLocked++
			}
		}(i)
	}
	ready.Wait()
	close(start)
	done.Wait()
	if notLocked > 20 {
		t.Errorf("%d calls got a PIN comparison (pin_invalid), want at most 20", notLocked)
	}
	if locked < callers-20 {
		t.Errorf("%d calls got pin_locked, want at least %d", locked, callers-20)
	}
	if n, _, _ := v.repo.Failures(context.Background(), "pin:ev1:ip:9.9.9.9"); n > 20 {
		t.Errorf("IP failure count = %d, want at most 20", n)
	}
}

func TestCorrectPinAfterNineteenIPFailuresStillJoinsAndKeepsIPBudget(t *testing.T) {
	v := newEnv(t, "1234")
	v.wrongTries(t, "2.2.2.2", 1, 19)
	if s, _, err := v.start(devN(99), "2.2.2.2", "1234"); err != nil || s.ID == "" {
		t.Fatalf("join with correct PIN: %+v %v", s, err)
	}
	if n, _, _ := v.repo.Failures(context.Background(), "pin:ev1:ip:2.2.2.2"); n != 19 {
		t.Errorf("IP failure count = %d, want 19 (a successful join uses no IP budget)", n)
	}
}

func TestCorrectPinClearsDeviceCounterButNotIPCounter(t *testing.T) {
	v := newEnv(t, "1234")
	for i := 0; i < 3; i++ {
		_, _, err := v.start(devN(1), "2.2.2.2", "0000")
		wantCode(t, err, apperr.PinInvalid)
	}
	if _, _, err := v.start(devN(1), "2.2.2.2", "1234"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if n, _, _ := v.repo.Failures(ctx, "pin:ev1:dev:"+devN(1)); n != 0 {
		t.Errorf("device failure count = %d, want 0", n)
	}
	if n, _, _ := v.repo.Failures(ctx, "pin:ev1:ip:2.2.2.2"); n != 3 {
		t.Errorf("IP failure count = %d, want 3", n)
	}
}

func TestSessionOfDeviceWithoutOneIsForbidden(t *testing.T) {
	v := newEnv(t, "")
	ents := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5}
	_, _, err := v.svc.Session(context.Background(), "ev1", device, ents)
	wantCode(t, err, apperr.Forbidden)
	if !strings.Contains(err.Error(), "no session for this device") {
		t.Errorf("error = %q, want it to say \"no session for this device\"", err)
	}
}

func TestSessionReturnsSessionAndAllowance(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	ents := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5}
	started, _, err := v.start(device, "1.1.1.1", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := v.repo.IncrementCounts(ctx, "ev1", device, 3, 1); err != nil {
		t.Fatal(err)
	}
	s, al, err := v.svc.Session(ctx, "ev1", device, ents)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != started.ID || al.PhotosLeft != 17 || al.VideosLeft != 4 {
		t.Fatalf("session %+v allowance %+v, want same session and 17/4", s, al)
	}
}

func TestIPv6ClientsOfOneSlash64ShareOneBudget(t *testing.T) {
	v := newEnv(t, "1234")
	ips := []string{"2001:db8:1:2::1", "2001:db8:1:2::abcd", "2001:db8:1:2:ffff::9"}
	for i := 1; i <= 20; i++ {
		_, _, err := v.start(devN(i), ips[i%len(ips)], "0000")
		if i < 20 {
			wantCode(t, err, apperr.PinInvalid)
		} else {
			wantCode(t, err, apperr.PinLocked) // the try reaching the limit locks
		}
	}
	_, _, err := v.start(devN(99), "2001:db8:1:2:1234::5", "1234")
	wantCode(t, err, apperr.PinLocked)
}

func TestIPv6ClientOfAnotherSlash64IsNotLocked(t *testing.T) {
	v := newEnv(t, "1234")
	v.wrongTries(t, "2001:db8:1:2::1", 1, 20)
	_, _, err := v.start(devN(99), "2001:db8:1:3::1", "0000")
	wantCode(t, err, apperr.PinInvalid)
}

func TestIPv4AddressesKeepTheirOwnBudgetAndMappedFormCountsAsIPv4(t *testing.T) {
	v := newEnv(t, "1234")
	v.wrongTries(t, "203.0.113.5", 1, 10)
	v.wrongTries(t, "::ffff:203.0.113.5", 11, 10)
	_, _, err := v.start(devN(99), "203.0.113.5", "1234")
	wantCode(t, err, apperr.PinLocked)
	// a neighbouring IPv4 address is a different key
	_, _, err = v.start(devN(98), "203.0.113.6", "0000")
	wantCode(t, err, apperr.PinInvalid)
}

func TestUnparsableIPIsAnOpaqueKeyAndNeverPanics(t *testing.T) {
	v := newEnv(t, "1234")
	for _, ip := range []string{"not-an-ip", "", "2001:db8::zz"} {
		v.wrongTries(t, ip, 1, 20)
		_, _, err := v.start(devN(99), ip, "1234")
		wantCode(t, err, apperr.PinLocked)
		_, _, err = v.start(devN(98), ip+"x", "0000")
		wantCode(t, err, apperr.PinInvalid)
		v.now = v.now.Add(16 * time.Minute)
	}
}

func TestCorrectPinRefundsTheSlash64Budget(t *testing.T) {
	v := newEnv(t, "1234")
	v.wrongTries(t, "2001:db8:1:2::1", 1, 19)
	for i := 0; i < 5; i++ {
		if _, _, err := v.start(devN(100+i), "2001:db8:1:2::beef", "1234"); err != nil {
			t.Fatalf("correct pin %d: %v", i, err)
		}
	}
	_, _, err := v.start(devN(50), "2001:db8:1:2::7", "0000")
	wantCode(t, err, apperr.PinLocked) // the 20th wrong try reaches the limit
	_, _, err = v.start(devN(51), "2001:db8:1:2::8", "0000")
	wantCode(t, err, apperr.PinLocked)
}
