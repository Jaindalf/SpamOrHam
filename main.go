package main

import (
	"encoding/gob"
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

func chance(x string, y map[string]int, tw int64, vocabSize float64) float64 {

	word := strings.ToUpper(x)
	prob := (float64(y[word]) + 1) / (float64(tw) + vocabSize)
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

func classifyEmail(fileName string, m *NaiveBayesModel) string {

	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	var content string = string(data)

	words := strings.Fields(content)

	// Start with log priors
	logSpam := math.Log(m.SpamPrior)
	logHam := math.Log(m.HamPrior)

	for _, word := range words {
		ps := chance(word, m.SpamBow, m.TotalSpamWords, m.VocabSize)
		ph := chance(word, m.HamBow, m.TotalHamWords, m.VocabSize)

		logSpam += math.Log(ps)
		logHam += math.Log(ph)
	}

	fmt.Println("Log Spam Score:", logSpam)
	fmt.Println("Log Ham Score:", logHam)

	if logSpam > logHam {
		return "SPAM"
	}
	return "HAM"
}

func trainModel() {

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

	file, err := os.Create("model.gob")
	if err != nil {
		log.Fatal("Error creating file", err)
	}

	defer file.Close()
	encoder := gob.NewEncoder(file)
	err = encoder.Encode(model)
	if err != nil {
		log.Fatal("Error encoding gob:", err)
	}

	fmt.Println("Data written to model.gob as Gob binary data.")

}

func loadModel(modelName string) NaiveBayesModel {

	file, err := os.Open(modelName)
	if err!=nil {
				fmt.Println("Error opeing the model", err)

	}
	defer file.Close()

	var modelInstance NaiveBayesModel
	decoder := gob.NewDecoder(file)
	errModel := decoder.Decode(&modelInstance)
	if errModel != nil {
		fmt.Println("Error decoding the model", errModel)
	}

	return modelInstance

}
func main() {

	var modelInstance = loadModel("model.gob")

	fmt.Println(modelInstance.HamPrior)

	classifyEmail(`C:\Users\Pranjal\Desktop\Projects\SpamOrHam\enron1\ham\4632.2001-05-29.farmer.ham.txt`, &modelInstance)

}
