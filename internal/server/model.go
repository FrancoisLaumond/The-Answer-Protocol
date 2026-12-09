package server

import (
	"log/slog"
	"net"
	"sync"
	"time"
)

const (
	maxPlayerHP = 100
	respawnHP   = 50
)

// ---------- Réponses JSON ----------

type lookResponse struct {
	Room    *Room    `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

type attackResponse struct {
	AttackerHP int    `json:"attacker_hp"`
	TargetHP   int    `json:"target_hp"`
	Damage     int    `json:"damage"`
	Status     string `json:"status"`
}

type statusResponse struct {
	HP     int    `json:"hp"`
	MaxHP  int    `json:"max_hp"`
	Status string `json:"status"`
}

type questResponse struct {
	QuestID     string `json:"quest_id"`
	Description string `json:"description"`
	Reward      string `json:"reward"`
	Status      string `json:"status"`
}

type questEntry struct {
	QuestID  string `json:"quest_id"`
	Status   string `json:"status"`
	Progress string `json:"progress,omitempty"`
}

// ---------- État du monde ----------

type Room struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
	Items       []string          `json:"-"`
	NPCs        []string          `json:"-"`
}

type Item struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Obtainable  bool   `json:"obtainable"`
}

type NPC struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Dialogue []string `json:"dialogue"`
	HP       int      `json:"hp"`
	Hostile  bool     `json:"hostile"`
	curHP    int
	talkIdx  int
}

type Quest struct {
	ID          string `json:"id"`
	Giver       string `json:"giver"`
	Type        string `json:"type"` // "fetch" ou "defeat"
	Target      string `json:"target"`
	Count       int    `json:"count"`
	Description string `json:"description"`
	Reward      string `json:"reward"`
	RewardHP    int    `json:"reward_hp"`
}

type Group struct {
	ID      string
	Leader  string
	Invited map[string]bool
}

// ---------- Serveur et joueurs ----------

type Server struct {
	mu        sync.Mutex
	start     string
	clients   map[string]*Client
	rooms     map[string]*Room
	items     map[string]*Item
	npcs      map[string]*NPC
	quests    map[string]*Quest
	groups    map[string]*Group
	log       *slog.Logger
	connLog   map[string][]time.Time
	nextGroup int
}

type QuestState struct {
	Status   string // "active" ou "completed"
	Progress int
}

type Client struct {
	conn       net.Conn
	name       string
	room       string
	inventory  []string
	group      string
	hp         int
	combatWith string
	defending  bool
	quests     map[string]*QuestState
	outbox     chan string
	done       chan struct{}
	once       sync.Once
	log        *slog.Logger
	ip         string
	opened     time.Time
	winStart   time.Time
	winCount   int
	floodHits  int
}

// ---------- Chargement du monde (world.json) ----------

type roomData struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
	Items       []string          `json:"items"`
	NPCs        []string          `json:"npcs"`
}

type worldFile struct {
	Start  string     `json:"start"`
	Rooms  []roomData `json:"rooms"`
	Items  []*Item    `json:"items"`
	NPCs   []*NPC     `json:"npcs"`
	Quests []*Quest   `json:"quests"`
}
