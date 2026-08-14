package main

import (
	"log"

	"server/db"
)

// seed fills an empty database with a few collectors and their shelves, so the
// app has something to show on a fresh checkout. Run with SEED=true.
func seed(store *db.Store) error {
	var count int
	if err := store.DB.QueryRow(`SELECT COUNT(*) FROM "user"`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		log.Println("database already has users, skipping seed")
		return nil
	}

	categories, err := store.Categories()
	if err != nil {
		return err
	}
	byName := map[string]int64{}
	for _, c := range categories {
		byName[c.Name] = c.Id
	}

	people := []struct {
		name, email, phone, bio string
	}{
		{"mara", "mara@example.com", "+48 600 100 200", "Sci-fi paperbacks and anything with a spaceship on the cover."},
		{"tomek", "tomek@example.com", "", "Vinyl, mostly jazz. Will trade almost anything for a good pressing."},
		{"ines", "ines@example.com", "+33 6 12 34 56 78", "Pokémon cards since 1999. Yes, I still have the binder."},
		{"kuba", "kuba@example.com", "", "Retro consoles and the games nobody finished."},
	}

	userIds := map[string]int64{}
	for _, p := range people {
		user, err := store.CreateUser(p.name, "password123", p.email, p.phone)
		if err != nil {
			return err
		}
		if _, err := store.UpdateProfile(user.Id, p.email, p.phone, p.bio); err != nil {
			return err
		}
		userIds[p.name] = user.Id
	}

	items := []struct {
		owner, category, title, description, condition, shelf string
		tags                                                  []string
	}{
		{"mara", "Books", "Dune - 1978 paperback", "Yellowed but complete, the classic Schoenherr cover.", "fair", "offer", []string{"sci-fi", "first print"}},
		{"mara", "Books", "Hyperion hardcover", "Read once, kept on a dark shelf ever since.", "mint", "offer", []string{"sci-fi"}},
		{"mara", "Vinyl records", "Any Bowie pressing", "Looking for Low or Heroes, sleeve condition matters more than the disc.", "good", "wanted", []string{"bowie"}},
		{"tomek", "Vinyl records", "Kind of Blue - 1997 reissue", "Plays clean, small ring wear on the sleeve.", "good", "offer", []string{"jazz", "miles davis"}},
		{"tomek", "Vinyl records", "Blue Train", "Original would be a dream, reissue also fine.", "good", "wanted", []string{"jazz", "coltrane"}},
		{"tomek", "Books", "Cortazar - Hopscotch", "Spanish edition, some pencil notes from a previous owner.", "fair", "offer", []string{"literature"}},
		{"ines", "Trading cards", "Charizard - Base Set (shadowless)", "Sleeved and toploaded since forever. Light edge wear.", "good", "offer", []string{"pokemon", "holo"}},
		{"ines", "Trading cards", "Neo Genesis Lugia", "Trading it for the right Eeveelution, ask me.", "mint", "offer", []string{"pokemon", "holo"}},
		{"ines", "Toys & figures", "Any Sylveon plush", "The bigger the better, my niece decided this for me.", "good", "wanted", []string{"pokemon", "plush"}},
		{"kuba", "Electronics", "Game Boy Color - grape", "Screen is scratch-free, battery cover included (rare!).", "good", "offer", []string{"nintendo", "handheld"}},
		{"kuba", "Electronics", "Sega Mega Drive II", "Boxed, with two pads and Sonic 2.", "good", "offer", []string{"sega", "console"}},
		{"kuba", "Trading cards", "Any 90s Magic dual land", "Condition can be rough, I just want to hold one.", "worn", "wanted", []string{"magic"}},
		{"kuba", "Comics", "Sandman vol. 1", "Trade bait - I have two copies somehow.", "good", "offer", []string{"vertigo", "gaiman"}},
	}

	for _, it := range items {
		categoryId, ok := byName[it.category]
		if !ok {
			categoryId = byName["Other"]
		}
		if _, err := store.CreateItem(
			userIds[it.owner], categoryId, it.title, it.description, it.condition, it.shelf, it.tags,
		); err != nil {
			return err
		}
	}

	return nil
}
