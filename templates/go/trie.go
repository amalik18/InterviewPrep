// Trie (Prefix Tree) data structure.
// Supports Insert, Search, and StartsWith operations.
// Time: O(m) per operation where m is the word/prefix length.
package main

import "fmt"

// TrieNode represents a single node in the trie.
type TrieNode struct {
	Children map[rune]*TrieNode
	IsEnd    bool
}

// NewTrieNode creates a new trie node.
func NewTrieNode() *TrieNode {
	return &TrieNode{
		Children: make(map[rune]*TrieNode),
		IsEnd:    false,
	}
}

// Trie represents the trie data structure.
type Trie struct {
	Root *TrieNode
}

// NewTrie creates a new trie.
func NewTrie() *Trie {
	return &Trie{Root: NewTrieNode()}
}

// Insert adds a word to the trie.
func (t *Trie) Insert(word string) {
	node := t.Root
	for _, ch := range word {
		if _, ok := node.Children[ch]; !ok {
			node.Children[ch] = NewTrieNode()
		}
		node = node.Children[ch]
	}
	node.IsEnd = true
}

// Search returns true if the exact word exists in the trie.
func (t *Trie) Search(word string) bool {
	node := t.find(word)
	return node != nil && node.IsEnd
}

// StartsWith returns true if any word in the trie starts with the given prefix.
func (t *Trie) StartsWith(prefix string) bool {
	return t.find(prefix) != nil
}

// find traverses the trie following the given prefix and returns the final node,
// or nil if the prefix is not in the trie.
func (t *Trie) find(prefix string) *TrieNode {
	node := t.Root
	for _, ch := range prefix {
		if _, ok := node.Children[ch]; !ok {
			return nil
		}
		node = node.Children[ch]
	}
	return node
}

func main() {
	trie := NewTrie()
	trie.Insert("apple")
	trie.Insert("app")
	fmt.Println(trie.Search("apple"))      // true
	fmt.Println(trie.Search("app"))        // true
	fmt.Println(trie.Search("ap"))         // false
	fmt.Println(trie.StartsWith("ap"))     // true
	fmt.Println(trie.StartsWith("banana")) // false
}
