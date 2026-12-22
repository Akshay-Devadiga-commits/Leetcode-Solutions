class Solution {
    minDeletion(s, k) {
        const count = new Map();
        for (const char of s) {
            count.set(char, (count.get(char) || 0) + 1);
        }

        if (count.size <= k) {
            return 0;
        }

        const freqs = Array.from(count.values()).sort((a, b) => a - b);
        let deletions = 0;
        const toDelete = freqs.length - k;
        for (let i = 0; i < toDelete; i++) {
            deletions += freqs[i];
        }

        return deletions;
    }
}