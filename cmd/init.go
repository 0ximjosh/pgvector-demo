package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"pgvector-demo/db"
	"pgvector-demo/embeddings"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Drop and recreate the foods table, then seed it with test data",
	RunE:  runInit,
}

type food struct {
	Name        string
	Description string
}

var foods = []food{
	// Mexican / Tex-Mex
	{"Chicken Tacos", "Two corn tortillas filled with grilled chicken breast, pico de gallo, cilantro, and lime"},
	{"Beef Tacos", "Two corn tortillas with seasoned ground beef, shredded cheddar, lettuce, and salsa"},
	{"Chicken Burrito", "Large flour tortilla wrapped with grilled chicken, cilantro rice, black beans, and sour cream"},
	{"Veggie Quesadilla", "Grilled flour tortilla filled with roasted peppers, onions, mushrooms, and melted jack cheese"},
	{"Nachos", "Tortilla chips loaded with seasoned beef, melted cheese, jalapeños, sour cream, and guacamole"},

	// Grilled & Proteins
	{"Grilled Chicken Breast", "6 oz boneless skinless chicken breast seasoned with lemon, garlic, and herbs"},
	{"Salmon Fillet", "Pan-seared 8 oz Atlantic salmon with dill butter and steamed asparagus"},
	{"NY Strip Steak", "10 oz New York strip steak with garlic mashed potatoes and roasted broccoli"},
	{"BBQ Pork Ribs", "Half rack of slow-smoked pork ribs glazed with house BBQ sauce and coleslaw"},
	{"Grilled Shrimp Skewers", "Jumbo shrimp marinated in garlic butter, skewered and grilled with bell peppers"},

	// Pasta & Italian
	{"Spaghetti Carbonara", "Al dente spaghetti tossed with pancetta, egg yolk, parmesan, and black pepper"},
	{"Fettuccine Alfredo", "Fettuccine pasta in a rich cream and parmesan sauce with grilled chicken"},
	{"Penne Arrabbiata", "Penne pasta with spicy tomato sauce, garlic, crushed red pepper, and fresh basil"},
	{"Mushroom Risotto", "Creamy arborio rice slowly cooked with mixed wild mushrooms, white wine, and parmesan"},
	{"Margherita Pizza", "Thin-crust pizza with San Marzano tomato sauce, fresh mozzarella, and basil leaves"},

	// Salads & Light
	{"Caesar Salad", "Romaine lettuce, house Caesar dressing, shaved parmesan, and garlic croutons"},
	{"Greek Salad", "Cucumber, tomato, kalamata olives, red onion, and feta cheese with oregano vinaigrette"},
	{"Cobb Salad", "Mixed greens topped with grilled chicken, avocado, bacon, hard-boiled egg, and blue cheese"},
	{"Avocado Toast", "Sourdough toast topped with smashed avocado, cherry tomatoes, red pepper flakes, and a poached egg"},
	{"Caprese Salad", "Sliced heirloom tomatoes, fresh mozzarella, and basil drizzled with aged balsamic and olive oil"},

	// Bowls & Grains
	{"Chicken Grain Bowl", "Grilled chicken breast over quinoa with roasted sweet potatoes, kale, and tahini dressing"},
	{"Teriyaki Salmon Bowl", "Glazed salmon over steamed white rice with edamame, shredded carrots, and sesame seeds"},
	{"Burrito Bowl", "Cilantro-lime rice, black beans, grilled chicken, corn salsa, guacamole, and pico de gallo"},
	{"Acai Bowl", "Blended acai with banana and almond milk, topped with granola, fresh berries, and honey"},
	{"Bibimbap", "Korean rice bowl with seasoned vegetables, bulgogi beef, fried egg, and gochujang sauce"},

	// Asian
	{"Pad Thai", "Rice noodles stir-fried with shrimp, egg, bean sprouts, green onions, peanuts, and tamarind sauce"},
	{"Chicken Fried Rice", "Day-old jasmine rice wok-tossed with chicken, peas, carrots, egg, and soy sauce"},
	{"Beef Ramen", "Rich tonkotsu broth with ramen noodles, braised beef, soft-boiled egg, nori, and bamboo shoots"},
	{"Miso Glazed Cod", "Black cod fillet marinated in white miso and sake, broiled and served with bok choy"},
	{"Shrimp Dumplings", "Steamed har gow dumplings filled with shrimp and bamboo shoots, served with soy dipping sauce"},

	// American Comfort
	{"Classic Cheeseburger", "Beef patty with American cheese, lettuce, tomato, pickles, and special sauce on a brioche bun"},
	{"BBQ Bacon Burger", "Beef patty with cheddar, crispy bacon, onion rings, and smoky BBQ sauce"},
	{"Fish and Chips", "Beer-battered cod fillet with thick-cut fries, malt vinegar, and tartar sauce"},
	{"Club Sandwich", "Triple-decker with turkey, bacon, Swiss cheese, lettuce, tomato, and mayo on sourdough"},
	{"Mac and Cheese", "Cavatappi pasta in three-cheese sauce with panko breadcrumb crust, baked golden brown"},

	// Soups & Stews
	{"Lobster Bisque", "Creamy bisque with fresh lobster, sherry, tarragon, and a drizzle of truffle oil"},
	{"French Onion Soup", "Slow-cooked caramelized onion broth topped with a crouton and melted Gruyère"},
	{"Chicken Tortilla Soup", "Spiced chicken broth with shredded chicken, black beans, corn, and crispy tortilla strips"},
	{"Clam Chowder", "New England style creamy soup with littleneck clams, potatoes, and smoky bacon"},
	{"Lentil Soup", "Hearty soup with red lentils, carrots, cumin, and a squeeze of lemon"},

	// Breakfast
	{"Eggs Benedict", "Poached eggs and Canadian bacon on an English muffin, smothered in hollandaise sauce"},
	{"Buttermilk Pancakes", "Fluffy stack of three pancakes with maple syrup, fresh berries, and whipped butter"},
	{"Veggie Omelette", "Three-egg omelette filled with spinach, mushrooms, bell peppers, and goat cheese"},
	{"Açaí Smoothie Bowl", "Thick blended açaí and frozen banana topped with sliced kiwi, coconut flakes, and chia seeds"},
	{"Breakfast Burrito", "Scrambled eggs, chorizo, roasted peppers, and pepper jack cheese wrapped in a flour tortilla"},
}

func runInit(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	url := os.Getenv("DATABASE_URL")

	fmt.Println("Enabling extensions...")
	if err := db.EnableExtensions(ctx, url); err != nil {
		return fmt.Errorf("enabling extensions: %w", err)
	}

	pool, err := db.Connect(ctx)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer pool.Close()

	fmt.Println("Setting up tables...")
	if err := db.Setup(ctx, pool); err != nil {
		return fmt.Errorf("setting up database: %w", err)
	}
	fmt.Println("Tables created.")

	client := embeddings.NewClient()

	fmt.Printf("Generating embeddings and inserting %d foods...\n\n", len(foods))
	for _, f := range foods {
		emb, err := client.Embed(ctx, f.Description)
		if err != nil {
			return fmt.Errorf("embedding %q: %w", f.Name, err)
		}
		if err := db.InsertFood(ctx, pool, f.Name, f.Description, emb); err != nil {
			return fmt.Errorf("inserting %q: %w", f.Name, err)
		}
		fmt.Printf("  + %s\n", f.Name)
	}

	fmt.Printf("\nDone! %d foods loaded.\n", len(foods))
	return nil
}
