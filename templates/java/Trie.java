// Trie (Prefix Tree) — insert, search, and prefix lookup.
// insert: O(m) time, search: O(m) time, startsWith: O(m) time,
// where m = length of the word/prefix. Space: O(n * m) for n words.

import java.util.*;

public class Trie {

    private static class TrieNode {
        Map<Character, TrieNode> children = new HashMap<>();
        boolean isEnd = false;
    }

    private final TrieNode root = new TrieNode();

    public void insert(String word) {
        TrieNode node = root;
        for (char ch : word.toCharArray()) {
            node.children.putIfAbsent(ch, new TrieNode());
            node = node.children.get(ch);
        }
        node.isEnd = true;
    }

    public boolean search(String word) {
        TrieNode node = find(word);
        return node != null && node.isEnd;
    }

    public boolean startsWith(String prefix) {
        return find(prefix) != null;
    }

    private TrieNode find(String prefix) {
        TrieNode node = root;
        for (char ch : prefix.toCharArray()) {
            if (!node.children.containsKey(ch)) {
                return null;
            }
            node = node.children.get(ch);
        }
        return node;
    }

    public static void main(String[] args) {
        Trie trie = new Trie();
        trie.insert("apple");
        trie.insert("app");

        System.out.println("search('apple'):   " + trie.search("apple"));     // true
        System.out.println("search('app'):     " + trie.search("app"));       // true
        System.out.println("search('ap'):      " + trie.search("ap"));        // false
        System.out.println("startsWith('ap'):  " + trie.startsWith("ap"));    // true
        System.out.println("startsWith('bat'): " + trie.startsWith("bat"));   // false
    }
}
