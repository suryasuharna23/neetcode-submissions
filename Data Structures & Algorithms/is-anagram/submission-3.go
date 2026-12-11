func isAnagram(s string, t string) bool {
	a := []rune(s)
	b := []rune(t)

	if len(a) != len(b) {
		return false;
	}

	used := make([]bool, len(b));

	for i:=0; i<len(a); i++{
		found := false 

		for j:=0; j<len(b); j++{
			if !used[j] && a[i] == b[j]{
				used[j] = true;
				found = true;
				break;
			}
		}

		if (!found) {
			return false;
		}
	}

	return true;
}
