
package proteintranslation

import "errors"

var (
	ErrInvalidBase = errors.New("invalid RNA base")
	ErrStop        = errors.New("stop codon")
)

func FromRNA(rna string) ([]string, error) {
	var res []string

	for i := 0; i < len(rna); i += 3 {
		if i+3 > len(rna) {
			return nil, ErrInvalidBase
		}

		sub := rna[i : i+3]

		aminoAcid, err := FromCodon(sub)

		if err == ErrStop {
			break
		}

		if err != nil {
			return nil, err
		}

		res = append(res, aminoAcid)
	}

	return res, nil
}

func FromCodon(codon string) (string, error) {
	acid := map[string]string{
		"AUG": "Methionine",

		"UUU": "Phenylalanine",
		"UUC": "Phenylalanine",

		"UUA": "Leucine",
		"UUG": "Leucine",

		"UCU": "Serine",
		"UCC": "Serine",
		"UCA": "Serine",
		"UCG": "Serine",

		"UAU": "Tyrosine",
		"UAC": "Tyrosine",

		"UGU": "Cysteine",
		"UGC": "Cysteine",

		"UGG": "Tryptophan",

		"UAA": "STOP",
		"UAG": "STOP",
		"UGA": "STOP",
	}

	aminoAcid, exists := acid[codon]

	if !exists {
		return "", ErrInvalidBase
	}

	if aminoAcid == "STOP" {
		return "", ErrStop
	}

	return aminoAcid, nil
}
