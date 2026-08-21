package main

import (
	"log"

	"server/db"
)

// Demo data for a freshly deployed site, so visitors see a populated shelf
// instead of an empty page. Run once with SEED=true.
//
// Everything created here is openly labelled as fake: the accounts are named
// demo_*, every listing carries the "demo" tag (the UI turns that into a
// visible badge) and every description opens with the same disclaimer. None of
// it is meant to look like a real person's belongings.
const demoTag = "demo"

// DemoNotice prefixes every generated description.
const demoNotice = "[DEMO LISTING — generated sample data, not a real item]"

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
		{"demo_mara", "demo.mara@example.invalid", "+00 000 000 001",
			"DEMO ACCOUNT — sample data for testing. Sci-fi paperbacks and anything with a spaceship on the cover."},
		{"demo_tomek", "demo.tomek@example.invalid", "",
			"DEMO ACCOUNT — sample data for testing. Vinyl, mostly jazz. Will trade almost anything for a good pressing."},
		{"demo_ines", "demo.ines@example.invalid", "+00 000 000 002",
			"DEMO ACCOUNT — sample data for testing. Pokémon cards since 1999. Yes, I still have the binder."},
		{"demo_kuba", "demo.kuba@example.invalid", "",
			"DEMO ACCOUNT — sample data for testing. Retro consoles and the games nobody finished."},
		{"demo_zofia", "demo.zofia@example.invalid", "+00 000 000 003",
			"DEMO ACCOUNT — sample data for testing. Stamps, coins, and small things in little envelopes."},
		{"demo_arno", "demo.arno@example.invalid", "",
			"DEMO ACCOUNT — sample data for testing. Comics, mostly the weird European ones."},
	}

	userIds := map[string]int64{}
	for _, p := range people {
		user, err := store.CreateUser(p.name, "demo-password-123", p.email, p.phone)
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
		// books
		{"demo_mara", "Books", "Dune — 1978 paperback", "Yellowed but complete, the classic Schoenherr cover.", "fair", "offer", []string{"sci-fi", "first print"}},
		{"demo_mara", "Books", "Hyperion — hardcover", "Read once, kept on a dark shelf ever since.", "mint", "offer", []string{"sci-fi"}},
		{"demo_mara", "Books", "Le Guin — The Dispossessed", "Spine creased from being lent out too often.", "good", "offer", []string{"sci-fi", "ursula k le guin"}},
		{"demo_tomek", "Books", "Cortázar — Hopscotch", "Spanish edition, pencil notes from a previous owner.", "fair", "offer", []string{"literature"}},
		{"demo_mara", "Books", "Any Kurt Vonnegut first edition", "Condition can be rough. I just want one on the shelf.", "worn", "wanted", []string{"literature"}},

		// vinyl
		{"demo_tomek", "Vinyl records", "Miles Davis — Kind of Blue (1997 reissue)", "Plays clean, small ring wear on the sleeve.", "good", "offer", []string{"jazz"}},
		{"demo_tomek", "Vinyl records", "Bill Evans — Waltz for Debby", "Mono pressing, light surface noise between tracks.", "fair", "offer", []string{"jazz"}},
		{"demo_tomek", "Vinyl records", "Coltrane — Blue Train", "Original would be a dream, a reissue is also fine.", "good", "wanted", []string{"jazz", "coltrane"}},
		{"demo_arno", "Vinyl records", "Kraftwerk — Trans-Europe Express", "German pressing, sleeve has a small split at the bottom.", "good", "offer", []string{"electronic"}},
		{"demo_mara", "Vinyl records", "Any David Bowie — Low or Heroes", "Sleeve condition matters more to me than the disc.", "good", "wanted", []string{"bowie"}},

		// trading cards
		{"demo_ines", "Trading cards", "Charizard — Base Set (shadowless)", "Sleeved and toploaded since forever. Light edge wear.", "good", "offer", []string{"pokemon", "holo"}},
		{"demo_ines", "Trading cards", "Neo Genesis — Lugia", "Trading it for the right Eeveelution, ask me.", "mint", "offer", []string{"pokemon", "holo"}},
		{"demo_ines", "Trading cards", "Jungle set — Snorlax", "Played with as a kid. It shows, honestly.", "worn", "offer", []string{"pokemon"}},
		{"demo_kuba", "Trading cards", "Any 90s Magic dual land", "Condition can be rough, I just want to hold one.", "worn", "wanted", []string{"magic"}},
		{"demo_ines", "Trading cards", "Umbreon — anything with Umbreon", "Yes I know. Yes I still want it.", "good", "wanted", []string{"pokemon"}},

		// electronics
		{"demo_kuba", "Electronics", "Game Boy Color — grape", "Screen scratch-free, battery cover included (rare!).", "good", "offer", []string{"nintendo", "handheld"}},
		{"demo_kuba", "Electronics", "Sega Mega Drive II", "Boxed, two pads and Sonic 2 included.", "good", "offer", []string{"sega", "console"}},
		{"demo_kuba", "Electronics", "Sony Walkman WM-EX194", "Belt replaced last year, plays perfectly.", "good", "offer", []string{"walkman", "cassette"}},
		{"demo_arno", "Electronics", "Polaroid SX-70", "Bellows intact — looking for one that still folds properly.", "fair", "wanted", []string{"camera"}},

		// toys & figures
		{"demo_ines", "Toys & figures", "Any Sylveon plush", "The bigger the better. My niece decided this for me.", "good", "wanted", []string{"pokemon", "plush"}},
		{"demo_arno", "Toys & figures", "Playmobil pirate ship (1978)", "Missing two cannons and one very small pirate.", "fair", "offer", []string{"playmobil", "vintage"}},
		{"demo_kuba", "Toys & figures", "Lego 6086 Black Knight's Castle", "Complete except the instruction booklet.", "good", "offer", []string{"lego"}},

		// comics
		{"demo_arno", "Comics", "Sandman vol. 1", "Trade bait — I somehow own two copies.", "good", "offer", []string{"vertigo", "gaiman"}},
		{"demo_arno", "Comics", "Moebius — Arzach", "French edition, oversized, gorgeous.", "mint", "offer", []string{"moebius", "bd"}},
		{"demo_arno", "Comics", "Corto Maltese — any album", "Italian or French, either is fine.", "good", "wanted", []string{"bd", "pratt"}},

		// stamps & coins
		{"demo_zofia", "Stamps & coins", "Polish 1930s stamp lot (24 pcs)", "Mounted in a small album, mixed condition.", "fair", "offer", []string{"stamps", "poland"}},
		{"demo_zofia", "Stamps & coins", "Austro-Hungarian krone coin, 1915", "Edge knock at 4 o'clock, otherwise sharp.", "good", "offer", []string{"coins"}},
		{"demo_zofia", "Stamps & coins", "Any pre-1950 airmail stamps", "Happy to take a whole messy envelope of them.", "worn", "wanted", []string{"stamps"}},

		// other
		{"demo_zofia", "Other", "Brass pocket compass", "Needle still settles true. Case has a dent.", "fair", "offer", []string{"instruments"}},
		{"demo_mara", "Other", "Vintage library date stamp", "From a school that closed in the 90s. Ink dried up.", "good", "offer", []string{"stationery"}},
	}

	for _, it := range items {
		categoryId, ok := byName[it.category]
		if !ok {
			categoryId = byName["Other"]
		}
		// every generated listing is tagged and prefixed, so nobody mistakes
		// it for something a real person is offering
		tags := append([]string{demoTag}, it.tags...)
		description := demoNotice + " " + it.description

		if _, err := store.CreateItem(
			userIds[it.owner], categoryId, it.title, description, it.condition, it.shelf, tags,
		); err != nil {
			return err
		}
	}

	log.Printf("seeded %d demo accounts and %d demo listings", len(people), len(items))
	return nil
}
