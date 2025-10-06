package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

var (
	url         string
	totalReq    int
	concurrency int
)

var rootCmd = &cobra.Command{
	Use:   "goexpert-desafio-stress-test",
	Short: "Ferramenta CLI para Stress Test HTTP",
	RunE: func(cmd *cobra.Command, args []string) error {
		if totalReq <= 0 {
			return fmt.Errorf("--requests deve ser > 0")
		}
		if concurrency <= 0 {
			return fmt.Errorf("--concurrency deve ser > 0")
		}

		start := time.Now()

		result, err := runLoadTest(url, totalReq, concurrency)
		if err != nil {
			return err
		}

		duration := time.Since(start)
		printReport(result, duration)
		return nil
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&url, "url", "u", "", "URL do serviço a ser testado")
	rootCmd.Flags().IntVarP(&totalReq, "requests", "r", 1, "Número total de requests")
	rootCmd.Flags().IntVarP(&concurrency, "concurrency", "c", 1, "Número de chamadas simultâneas")
	rootCmd.MarkFlagRequired("url")
}
