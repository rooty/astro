package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"astro-service/internal/divination"
	"astro-service/internal/domain"
)

// SavedDivination stores one Tarot/Runes/I-Ching/AstroDice reading belonging to a profile.
type SavedDivination struct {
	ID         string                      `json:"id"`
	CreatedAt  time.Time                   `json:"created_at"`
	ShareToken string                      `json:"share_token,omitempty"`
	Note       string                      `json:"note,omitempty"`
	Result     divination.DivinationResult `json:"result"`
}

// SavedCalculation stores one generated calculation belonging to a profile.
type SavedCalculation struct {
	ID            string             `json:"id"`
	CreatedAt     time.Time          `json:"created_at"`
	City          string             `json:"city,omitempty"`
	ShareToken    string             `json:"share_token,omitempty"`
	AlgorithmID   string             `json:"algorithm_id"`
	AlgorithmName string             `json:"algorithm_name"`
	Result        domain.ChartResult `json:"result"`
}

// ProfileBase stores a user's default birth parameters for repeated calculations.
type ProfileBase struct {
	DatesRaw string  `json:"dates_raw,omitempty"`
	City     string  `json:"city,omitempty"`
	Timezone string  `json:"timezone,omitempty"`
	Lat      float64 `json:"lat,omitempty"`
	Lon      float64 `json:"lon,omitempty"`
}

// Profile represents a user/client profile that owns multiple saved calculations.
type Profile struct {
	ID           string             `json:"id"`
	OwnerEmail   string             `json:"owner_email,omitempty"`
	Name         string             `json:"name"`
	Base         ProfileBase        `json:"base,omitempty"`
	CreatedAt    time.Time          `json:"created_at"`
	Calculations []SavedCalculation `json:"calculations"`
	Divinations  []SavedDivination  `json:"divinations,omitempty"`
}

type fileData struct {
	Profiles []Profile `json:"profiles"`
}

// Store persists user profiles and their calculations in a JSON file.
type Store struct {
	mu       sync.RWMutex
	filePath string
	profiles []Profile
}

// NewStore opens or initializes a Store at filePath.
func NewStore(filePath string) (*Store, error) {
	s := &Store{filePath: filePath}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := os.ReadFile(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.profiles = nil
			return nil
		}
		return fmt.Errorf("read store: %w", err)
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		s.profiles = nil
		return nil
	}
	var data fileData
	if err := json.Unmarshal(raw, &data); err != nil {
		return fmt.Errorf("decode store: %w", err)
	}
	s.profiles = data.Profiles
	return nil
}

func (s *Store) saveLocked() error {
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	payload, err := json.MarshalIndent(fileData{Profiles: s.profiles}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode store: %w", err)
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, payload, 0o600); err != nil {
		return fmt.Errorf("write tmp store: %w", err)
	}
	if err := os.Rename(tmp, s.filePath); err != nil {
		return fmt.Errorf("rename store: %w", err)
	}
	return nil
}

// CreateProfile creates and persists a new profile with optional base birth data.
func (s *Store) CreateProfile(ownerEmail, name string, base ...ProfileBase) (Profile, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Profile{}, errors.New("имя пользователя не может быть пустым")
	}
	id, err := newID()
	if err != nil {
		return Profile{}, err
	}

	var b ProfileBase
	if len(base) > 0 {
		b = base[0]
		if err := validateProfileBase(b); err != nil {
			return Profile{}, err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	p := Profile{
		ID:         id,
		OwnerEmail: strings.ToLower(strings.TrimSpace(ownerEmail)),
		Name:       name,
		Base:       b,
		CreatedAt:  time.Now().UTC(),
	}
	prev := s.profiles
	s.profiles = append(s.profiles, p)
	if err := s.saveLocked(); err != nil {
		s.profiles = prev
		return Profile{}, err
	}
	return p, nil
}

// UpdateProfileBase updates the base birth data of an existing profile.
func (s *Store) UpdateProfileBase(ownerEmail, profileID string, base ProfileBase) error {
	if err := validateProfileBase(base); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return errors.New("доступ к профилю запрещён")
		}
		prev := s.profiles[i].Base
		s.profiles[i].Base = base
		if err := s.saveLocked(); err != nil {
			s.profiles[i].Base = prev
			return err
		}
		return nil
	}
	return fmt.Errorf("профиль %s не найден", profileID)
}

// ListProfiles returns profiles visible to ownerEmail (all if ownerEmail is empty).
func (s *Store) ListProfiles(ownerEmail string) []Profile {
	s.mu.RLock()
	defer s.mu.RUnlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	var out []Profile
	for _, p := range s.profiles {
		if owner != "" && p.OwnerEmail != "" && p.OwnerEmail != owner {
			continue
		}
		cp := p
		cp.Calculations = append([]SavedCalculation(nil), p.Calculations...)
		cp.Divinations = append([]SavedDivination(nil), p.Divinations...)
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

// GetProfile returns a single profile by ID if accessible to ownerEmail.
func (s *Store) GetProfile(ownerEmail, profileID string) (Profile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for _, p := range s.profiles {
		if p.ID != profileID {
			continue
		}
		if owner != "" && p.OwnerEmail != "" && p.OwnerEmail != owner {
			return Profile{}, false
		}
		cp := p
		cp.Calculations = append([]SavedCalculation(nil), p.Calculations...)
		cp.Divinations = append([]SavedDivination(nil), p.Divinations...)
		// Most recent calculations first
		sort.Slice(cp.Calculations, func(i, j int) bool {
			return cp.Calculations[i].CreatedAt.After(cp.Calculations[j].CreatedAt)
		})
		sort.Slice(cp.Divinations, func(i, j int) bool {
			return cp.Divinations[i].CreatedAt.After(cp.Divinations[j].CreatedAt)
		})
		return cp, true
	}
	return Profile{}, false
}

// AddCalculation appends a calculation result to the given profile and persists it.
func (s *Store) AddCalculation(ownerEmail, profileID, city string, res domain.ChartResult) (SavedCalculation, error) {
	id, err := newID()
	if err != nil {
		return SavedCalculation{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return SavedCalculation{}, errors.New("доступ к профилю запрещён")
		}
		calc := SavedCalculation{
			ID:            id,
			CreatedAt:     time.Now().UTC(),
			City:          strings.TrimSpace(city),
			AlgorithmID:   res.AlgorithmID,
			AlgorithmName: res.AlgorithmName,
			Result:        res,
		}
		prevCalcs := s.profiles[i].Calculations
		s.profiles[i].Calculations = append(s.profiles[i].Calculations, calc)
		if err := s.saveLocked(); err != nil {
			s.profiles[i].Calculations = prevCalcs
			return SavedCalculation{}, err
		}
		return calc, nil
	}
	return SavedCalculation{}, fmt.Errorf("профиль %s не найден", profileID)
}

// DeleteCalculation removes a saved calculation from a profile.
func (s *Store) DeleteCalculation(ownerEmail, profileID, calcID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return errors.New("доступ к профилю запрещён")
		}
		calcs := s.profiles[i].Calculations
		for j, c := range calcs {
			if c.ID == calcID {
				next := make([]SavedCalculation, 0, len(calcs)-1)
				next = append(next, calcs[:j]...)
				next = append(next, calcs[j+1:]...)
				s.profiles[i].Calculations = next
				if err := s.saveLocked(); err != nil {
					s.profiles[i].Calculations = calcs
					return err
				}
				return nil
			}
		}
		return fmt.Errorf("расчёт %s не найден", calcID)
	}
	return fmt.Errorf("профиль %s не найден", profileID)
}

// EnableShare ensures a calculation has a public share token and returns it.
func (s *Store) EnableShare(ownerEmail, profileID, calcID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return "", errors.New("доступ к профилю запрещён")
		}
		for j := range s.profiles[i].Calculations {
			if s.profiles[i].Calculations[j].ID == calcID {
				if s.profiles[i].Calculations[j].ShareToken != "" {
					return s.profiles[i].Calculations[j].ShareToken, nil
				}
				tok, err := newToken(12)
				if err != nil {
					return "", err
				}
				prevTok := s.profiles[i].Calculations[j].ShareToken
				s.profiles[i].Calculations[j].ShareToken = tok
				if err := s.saveLocked(); err != nil {
					s.profiles[i].Calculations[j].ShareToken = prevTok
					return "", err
				}
				return tok, nil
			}
		}
		return "", fmt.Errorf("расчёт %s не найден", calcID)
	}
	return "", fmt.Errorf("профиль %s не найден", profileID)
}

// RevokeShare removes the public share token from a calculation.
func (s *Store) RevokeShare(ownerEmail, profileID, calcID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return errors.New("доступ к профилю запрещён")
		}
		for j := range s.profiles[i].Calculations {
			if s.profiles[i].Calculations[j].ID == calcID {
				prevTok := s.profiles[i].Calculations[j].ShareToken
				s.profiles[i].Calculations[j].ShareToken = ""
				if err := s.saveLocked(); err != nil {
					s.profiles[i].Calculations[j].ShareToken = prevTok
					return err
				}
				return nil
			}
		}
		return fmt.Errorf("расчёт %s не найден", calcID)
	}
	return fmt.Errorf("профиль %s не найден", profileID)
}

// GetByShareToken looks up a publicly shared calculation by its token.
func (s *Store) GetByShareToken(token string) (string, SavedCalculation, bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", SavedCalculation{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, p := range s.profiles {
		for _, c := range p.Calculations {
			if c.ShareToken != "" && c.ShareToken == token {
				return p.Name, c, true
			}
		}
	}
	return "", SavedCalculation{}, false
}

// AddDivination appends a divination reading to the given profile and persists it.
func (s *Store) AddDivination(ownerEmail, profileID string, res divination.DivinationResult) (SavedDivination, error) {
	id, err := newID()
	if err != nil {
		return SavedDivination{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return SavedDivination{}, errors.New("доступ к профилю запрещён")
		}
		item := SavedDivination{
			ID:        id,
			CreatedAt: time.Now().UTC(),
			Result:    res,
		}
		prevDivs := s.profiles[i].Divinations
		s.profiles[i].Divinations = append(s.profiles[i].Divinations, item)
		if err := s.saveLocked(); err != nil {
			s.profiles[i].Divinations = prevDivs
			return SavedDivination{}, err
		}
		return item, nil
	}
	return SavedDivination{}, fmt.Errorf("профиль %s не найден", profileID)
}

// UpdateDivinationNote saves or updates a user reflection note ("что произошло на самом деле") on a reading.
func (s *Store) UpdateDivinationNote(ownerEmail, profileID, divID, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return errors.New("доступ к профилю запрещён")
		}
		for j := range s.profiles[i].Divinations {
			if s.profiles[i].Divinations[j].ID == divID {
				prevNote := s.profiles[i].Divinations[j].Note
				s.profiles[i].Divinations[j].Note = strings.TrimSpace(note)
				if err := s.saveLocked(); err != nil {
					s.profiles[i].Divinations[j].Note = prevNote
					return err
				}
				return nil
			}
		}
		return fmt.Errorf("расклад %s не найден", divID)
	}
	return fmt.Errorf("профиль %s не найден", profileID)
}

// DeleteDivination removes a saved divination reading from a profile.
func (s *Store) DeleteDivination(ownerEmail, profileID, divID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return errors.New("доступ к профилю запрещён")
		}
		divs := s.profiles[i].Divinations
		for j, d := range divs {
			if d.ID == divID {
				next := make([]SavedDivination, 0, len(divs)-1)
				next = append(next, divs[:j]...)
				next = append(next, divs[j+1:]...)
				s.profiles[i].Divinations = next
				if err := s.saveLocked(); err != nil {
					s.profiles[i].Divinations = divs
					return err
				}
				return nil
			}
		}
		return fmt.Errorf("расклад %s не найден", divID)
	}
	return fmt.Errorf("профиль %s не найден", profileID)
}

// EnableDivinationShare ensures a saved divination reading has a public share token.
func (s *Store) EnableDivinationShare(ownerEmail, profileID, divID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return "", errors.New("доступ к профилю запрещён")
		}
		for j := range s.profiles[i].Divinations {
			if s.profiles[i].Divinations[j].ID == divID {
				if s.profiles[i].Divinations[j].ShareToken != "" {
					return s.profiles[i].Divinations[j].ShareToken, nil
				}
				tok, err := newToken(12)
				if err != nil {
					return "", err
				}
				prevTok := s.profiles[i].Divinations[j].ShareToken
				s.profiles[i].Divinations[j].ShareToken = tok
				if err := s.saveLocked(); err != nil {
					s.profiles[i].Divinations[j].ShareToken = prevTok
					return "", err
				}
				return tok, nil
			}
		}
		return "", fmt.Errorf("расклад %s не найден", divID)
	}
	return "", fmt.Errorf("профиль %s не найден", profileID)
}

// RevokeDivinationShare removes the public share token from a saved divination reading.
func (s *Store) RevokeDivinationShare(ownerEmail, profileID, divID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	owner := strings.ToLower(strings.TrimSpace(ownerEmail))
	for i := range s.profiles {
		if s.profiles[i].ID != profileID {
			continue
		}
		if owner != "" && s.profiles[i].OwnerEmail != "" && s.profiles[i].OwnerEmail != owner {
			return errors.New("доступ к профилю запрещён")
		}
		for j := range s.profiles[i].Divinations {
			if s.profiles[i].Divinations[j].ID == divID {
				prevTok := s.profiles[i].Divinations[j].ShareToken
				s.profiles[i].Divinations[j].ShareToken = ""
				if err := s.saveLocked(); err != nil {
					s.profiles[i].Divinations[j].ShareToken = prevTok
					return err
				}
				return nil
			}
		}
		return fmt.Errorf("расклад %s не найден", divID)
	}
	return fmt.Errorf("профиль %s не найден", profileID)
}

// GetDivinationByShareToken looks up a publicly shared divination reading by token.
func (s *Store) GetDivinationByShareToken(token string) (string, SavedDivination, bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", SavedDivination{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, p := range s.profiles {
		for _, d := range p.Divinations {
			if d.ShareToken != "" && d.ShareToken == token {
				return p.Name, d, true
			}
		}
	}
	return "", SavedDivination{}, false
}

func newID() (string, error) {
	return newToken(8)
}

func newToken(bytesLen int) (string, error) {
	b := make([]byte, bytesLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func validateProfileBase(b ProfileBase) error {
	if math.IsNaN(b.Lat) || math.IsInf(b.Lat, 0) || b.Lat < -90 || b.Lat > 90 {
		return fmt.Errorf("некорректная широта: %v (допустимо от -90 до 90)", b.Lat)
	}
	if math.IsNaN(b.Lon) || math.IsInf(b.Lon, 0) || b.Lon < -180 || b.Lon > 180 {
		return fmt.Errorf("некорректная долгота: %v (допустимо от -180 до 180)", b.Lon)
	}
	return nil
}
