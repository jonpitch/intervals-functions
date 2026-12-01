package main

import (
	"errors"
	"fmt"
	"intervals-functions/api/garmin"
	"intervals-functions/api/intervals"
	"intervals-functions/utils/connect"
	"intervals-functions/utils/ptr"
	"log"
	"math"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/joho/godotenv"
)

func main() {
	_, found := os.LookupEnv("IS_NETLIFY")
	if !found {
		fmt.Println("not netlify environment, loading .env")
		err := godotenv.Load("../../.env")
		if err != nil {
			log.Fatal("Error loading .env file")
		}

		_, err = garminToIntervals()
		if err != nil {
			log.Fatalf("an error occurred: %v", err)
		}
	} else {
		lambda.Start(handler)
	}
}

// lambda function handler
func handler(_ events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	status, err := garminToIntervals()
	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Body:       "done",
	}, err
}

func garminToIntervals() (int, error) {
	garminApiKey := os.Getenv("GARMIN_API_KEY")
	if garminApiKey == "" {
		return 500, errors.New("GARMIN_API_KEY is not set")
	}

	intervalsAthleteID := os.Getenv("INTERVALS_ATHLETE_ID")
	intervalsApiKey := os.Getenv("INTERVALS_API_KEY")
	if intervalsAthleteID == "" || intervalsApiKey == "" {
		return 500, errors.New("INTERVALS_ATHLETE_ID or INTERVALS_API_KEY is not set")
	}

	garminClient, err := garmin.NewGarminClient(garminApiKey)
	if err != nil {
		return 500, fmt.Errorf("create Garmin client: %w", err)
	}

	yesterday := time.Now().AddDate(0, 0, -1)
	sleepResponse, err := garminClient.GetDailySleepSummariesByDate(yesterday, yesterday)
	if err != nil {
		return 500, fmt.Errorf("get daily sleep: %w", err)
	}

	dailySummaryResponse, err := garminClient.GetDailySummary(yesterday, yesterday)
	if err != nil {
		return 500, fmt.Errorf("get daily summary: %w", err)
	}

	weightResponse, err := garminClient.GetWeight(yesterday, yesterday)
	if err != nil {
		return 500, fmt.Errorf("get weight: %w", err)
	}

	hrvResponse, err := garminClient.GetHrvDailySummaries(yesterday, yesterday)
	if err != nil {
		return 500, fmt.Errorf("get hrv: %w", err)
	}

	if len(sleepResponse) == 0 && len(dailySummaryResponse) == 0 &&
		len(weightResponse) == 0 && len(hrvResponse) == 0 {
		fmt.Printf("no Garmin wellness data returned for %v\n", yesterday.Format("2006-01-02"))
		return 200, nil
	}

	fmt.Printf("get intervals wellness record for %v\n", yesterday.Format("2006-01-02"))
	intervalsClient := intervals.NewIntervalsClient(intervals.APIURL, intervalsApiKey, intervalsAthleteID)
	wellness, err := intervalsClient.GetWellnessRecord(yesterday)
	if err != nil {
		return 500, err
	}

	fmt.Println("updating intervals wellness record...")
	err = intervalsClient.UpdateWellnessRecord(buildGarminWellnessRecord(
		wellness.ID,
		sleepResponse,
		dailySummaryResponse,
		weightResponse,
		hrvResponse,
	))

	if err != nil {
		return 500, err
	}

	return 200, nil
}

// buildGarminWellnessRecord builds an Intervals WellnessRecord from Garmin wellness data.
func buildGarminWellnessRecord(
	id intervals.WellnessRecordID,
	sleepResponse []garmin.DailySleepResponse,
	dailySummaryResponse []garmin.DailySummaryData,
	weightResponse []garmin.DailyWeightSummary,
	hrvResponse []garmin.HrvSummary,
) intervals.WellnessRecord {
	record := intervals.WellnessRecord{ID: id}

	if len(sleepResponse) > 0 {
		sleep := sleepResponse[0]
		record.SleepLightTimeSeconds = ptr.Int(sleep.LightSleepSeconds)
		record.SleepDeepTimeSeconds = ptr.Int(sleep.DeepSleepSeconds)
		record.SleepRemTimeSeconds = ptr.Int(sleep.RemSleepSeconds)
		record.SleepAwakeTimeSeconds = ptr.Int(sleep.AwakeSleepSeconds)
		record.SleepNeedMinutes = ptr.Int(sleep.SleepNeed.ActualMinutes)
		record.SleepQuality = connect.GarminSleepQualityToIntervalsSleepQuality(sleep.SleepScores.Overall.Qaulifier)
		record.SleepScore = ptr.Float(float64(sleep.SleepScores.Overall.Value))
		record.Respiration = ptr.Float(sleep.AverageRespiration)
		record.OxygenSaturation = ptr.Float(sleep.AverageSpo2)
	}

	if len(dailySummaryResponse) > 0 {
		summary := dailySummaryResponse[0]
		stressAvg := connect.GarminStressToIntervalsStress(summary.Stress.AverageLevel)
		record.BodyBatteryMin = ptr.Int(summary.BodyBattery.MinValue)
		record.BodyBatteryMax = ptr.Int(summary.BodyBattery.MaxValue)
		record.Stress = &stressAvg
		record.RestStressSeconds = ptr.Int(summary.Stress.RestDurationInMillis / 1000)
		record.LowStressSeconds = ptr.Int(summary.Stress.LowStressDurationInMillis / 1000)
		record.MediumStressSeconds = ptr.Int(summary.Stress.MediumStressDurationInMillis / 1000)
		record.HighStressSeconds = ptr.Int(summary.Stress.HighStressDurationInMillis / 1000)
		record.RestingHr = ptr.Int(int(math.Round(summary.HeartRate.RestingValue)))
	}

	if len(weightResponse) > 0 {
		weight := weightResponse[0].LatestWeight
		record.BodyFat = ptr.Float(weight.BodyFat)
		record.MuscleMass = ptr.Float(weight.MuscleMassInGrams / 1000)
		// Weight is intentionally excluded; it is already synced natively by Intervals.
	}

	if len(hrvResponse) > 0 {
		record.HrvRmssd = ptr.Float(hrvResponse[0].LastNightAvg)
	}

	return record
}
