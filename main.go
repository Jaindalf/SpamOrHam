package main

import (
	"fmt"
	"log"
	"os"

	"io/fs"

	"math"
	"path/filepath"
	"strings"
)

type NaiveBayesModel struct {
	SpamBow        map[string]int
	HamBow         map[string]int
	TotalSpamWords int64
	TotalHamWords  int64
	VocabSize      float64
	SpamPrior      float64
	HamPrior       float64
}

func chance(x string, y map[string]int, tw int, vocabSize float64) float64 {

	word := strings.ToUpper(x)
	prob := (float64(y[word]) + 1) / (float64(tw) + vocabSize)
	fmt.Println("The probability of ", x, "is :", prob)
	return prob

}

func addToBow(fileName string, bow map[string]int) {

	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	var content string = string(data)

	words := strings.Fields(content)

	for _, word := range words {
		uword := strings.ToUpper(word)
		bow[uword] += 1

	}
}

func addDirToBow(root string, bow map[string]int) uint64 {
	count := 0

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			fmt.Println("File:", path)
			addToBow(path, bow)
			count++
		}

		return nil
	})

	if err != nil {
		log.Fatal(err)
	}

	return uint64(count)

}

func totalWordsInBow(bow map[string]int) int64 {
	total := 0
	for _, count := range bow {
		total += count
	}
	return int64(total)
}

func classifyWord(word string, m *NaiveBayesModel) {

	pws := math.Log(chance(word, m.SpamBow, int(totalWordsInBow(m.SpamBow)), m.VocabSize)) //how  many times is testWord in SpamBow
	pwh := math.Log(chance(word, m.HamBow, int(totalWordsInBow(m.HamBow)), m.VocabSize))   //how  many times is testWord in HamBow
	psw := math.Log((pws * float64(m.SpamPrior)) / ((pws * float64(m.SpamPrior)) + (pwh * float64(m.HamPrior))))
	psh := math.Log((pwh * float64(m.HamPrior)) / ((pwh * float64(m.HamPrior)) + (pws * float64(m.SpamPrior))))
	fmt.Println("P(S/W):", psw)
	fmt.Println("P(S/H):", psh)

}

func main() {

	HamBow := make(map[string]int)
	SpamBow := make(map[string]int)

	HamRoot := `C:\Users\Pranjal\Desktop\Projects\SpamOrHam\enron1\ham`
	SpamRoot := `C:\Users\Pranjal\Desktop\Projects\SpamOrHam\enron1\spam`

	HamMails := addDirToBow(HamRoot, HamBow)
	SpamMails := addDirToBow(SpamRoot, SpamBow)

	TotalMails := HamMails + SpamMails

	HamProbability := float64(HamMails) / float64(TotalMails)
	SpamProbability := float64(SpamMails) / float64(TotalMails)

	totalWords := totalWordsInBow(HamBow) + totalWordsInBow(SpamBow)

	vocab := make(map[string]bool)

	for word := range HamBow {
		vocab[word] = true
	}
	for word := range SpamBow {
		vocab[word] = true
	}

	vocabSize := float64(len(vocab))

	fmt.Printf("Total words: %d\n", totalWords)

	model := &NaiveBayesModel{
		SpamBow:        SpamBow,
		HamBow:         HamBow,
		TotalSpamWords: totalWordsInBow(SpamBow),
		TotalHamWords:  totalWordsInBow(HamBow),
		VocabSize:      vocabSize,
		SpamPrior:      SpamProbability,
		HamPrior:       HamProbability,
	}

	//let the word to be tested be "treatment"

	testWord := "people"

	classifyWord(testWord,model)


	

}
