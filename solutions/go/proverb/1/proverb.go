// converts an array of words into a seemingly sensible proverb

package proverb

func Proverb(rhyme []string) []string {
	var res []string
	for i := 1; i < len(rhyme); i++ {
		s := "For want of a "+rhyme[i-1]+" the "+rhyme[i]+" was lost."
		res = append(res, s)
	}
	if len(rhyme) > 0{
		res = append(res, "And all for the want of a "+rhyme[0]+".")
	}
	return res
}
