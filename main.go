package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/vmachadoss/poke-client/client"
	"github.com/vmachadoss/poke-client/service"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("use: poke-client <nome do pokémon>")
	}
	name := os.Args[1]

	// fmt.Print("Digite o nome do pokémon: ")

	// var name string
	// fmt.Scan(&name)

	c := client.New("https://pokeapi.co/api/v2/", 10*time.Second)
	svc := service.NewPokemonService(c)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	p, err := svc.GetPokemon(ctx, name)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Fatal("busca cancelada: tempo limite excedido")
		}
		log.Fatal(err)
	}
	fmt.Printf("Nome: %s\n", p.Name)
	fmt.Printf("Tipos: %s\n", strings.Join(svc.Types(p), ", "))
	fmt.Printf("Altura: %d\n", p.Height)
	fmt.Printf("Peso: %d\n", p.Weight)

	fmt.Println("\nPrimeiros 5 pokémons:")
	list, err := svc.ListPokemons(ctx, 5)
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range list {
		fmt.Printf("- %s\n", p.Name)
	}
}
