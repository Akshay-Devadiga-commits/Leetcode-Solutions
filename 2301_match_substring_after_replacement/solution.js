class Solution {
    matchReplacement(s, sub, mappings) {
        const isMapped = Array.from({ length: 128 }, () => Array(128).fill(false));

        for (const [oldChar, newChar] of mappings) {
            isMapped[oldChar.charCodeAt(0)][newChar.charCodeAt(0)] = true;
        }

        for (let i = 0; i <= s.length - sub.length; i++) {
            if (this._canTransform(s, i, sub, isMapped)) {
                return true;
            }
        }

        return false;
    }

    _canTransform(s, start, sub, isMapped) {
        for (let i = 0; i < sub.length; i++) {
            const a = sub.charCodeAt(i);
            const b = s.charCodeAt(start + i);
            if (a !== b && !isMapped[a][b]) {
                return false;
            }
        }
        return true;
    }
}