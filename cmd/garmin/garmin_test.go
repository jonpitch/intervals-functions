package main

import (
	"testing"

	"intervals-functions/api/garmin"
	"intervals-functions/api/intervals"
	"intervals-functions/utils/connect"
)

func TestBuildGarminWellnessRecordMapsAvailableSources(t *testing.T) {
	record := buildGarminWellnessRecord(
		"2026-12-01",
		[]garmin.DailySleepResponse{{
			LightSleepSeconds:  100,
			DeepSleepSeconds:   200,
			RemSleepSeconds:    300,
			AwakeSleepSeconds:  40,
			SleepNeed:          garmin.SleepNeed{ActualMinutes: 480},
			SleepScores:        garmin.SleepScores{Overall: garmin.OverallSleepScore{Value: 85, Qaulifier: connect.Good}},
			AverageRespiration: 15.5,
			AverageSpo2:        97.2,
		}},
		[]garmin.DailySummaryData{{
			BodyBattery: garmin.BodyBattery{MinValue: 20, MaxValue: 90},
			Stress: garmin.Stress{
				AverageLevel:                 40,
				RestDurationInMillis:         1_000,
				LowStressDurationInMillis:    2_000,
				MediumStressDurationInMillis: 3_000,
				HighStressDurationInMillis:   4_000,
			},
			HeartRate: garmin.HeartRate{RestingValue: 55.6},
		}},
		[]garmin.DailyWeightSummary{{LatestWeight: garmin.LatestWeight{
			BodyFat:           18.5,
			MuscleMassInGrams: 42_500,
		}}},
		[]garmin.HrvSummary{{LastNightAvg: 62.3}},
	)

	if record.ID != "2026-12-01" {
		t.Errorf("ID = %q, want 2026-12-01", record.ID)
	}
	assertInt := func(name string, value *int, want int) {
		t.Helper()
		if value == nil || *value != want {
			t.Errorf("%s = %v, want %d", name, value, want)
		}
	}
	assertFloat := func(name string, value *float64, want float64) {
		t.Helper()
		if value == nil || *value != want {
			t.Errorf("%s = %v, want %g", name, value, want)
		}
	}

	assertInt("BodyBatteryMin", record.BodyBatteryMin, 20)
	assertInt("BodyBatteryMax", record.BodyBatteryMax, 90)
	assertInt("SleepLightTimeSeconds", record.SleepLightTimeSeconds, 100)
	assertInt("SleepDeepTimeSeconds", record.SleepDeepTimeSeconds, 200)
	assertInt("SleepRemTimeSeconds", record.SleepRemTimeSeconds, 300)
	assertInt("SleepAwakeTimeSeconds", record.SleepAwakeTimeSeconds, 40)
	assertInt("SleepNeedMinutes", record.SleepNeedMinutes, 480)
	assertInt("RestStressSeconds", record.RestStressSeconds, 1)
	assertInt("LowStressSeconds", record.LowStressSeconds, 2)
	assertInt("MediumStressSeconds", record.MediumStressSeconds, 3)
	assertInt("HighStressSeconds", record.HighStressSeconds, 4)
	assertInt("RestingHr", record.RestingHr, 56)
	assertFloat("SleepScore", record.SleepScore, 85)
	assertFloat("Respiration", record.Respiration, 15.5)
	assertFloat("OxygenSaturation", record.OxygenSaturation, 97.2)
	assertFloat("BodyFat", record.BodyFat, 18.5)
	assertFloat("MuscleMass", record.MuscleMass, 42.5)
	assertFloat("HrvRmssd", record.HrvRmssd, 62.3)
	if record.Stress == nil || *record.Stress != intervals.AvgStress {
		t.Errorf("Stress = %v, want %v", record.Stress, intervals.AvgStress)
	}
	if record.SleepQuality == nil || *record.SleepQuality != intervals.GoodSleepQuality {
		t.Errorf("SleepQuality = %v, want %v", record.SleepQuality, intervals.GoodSleepQuality)
	}
	if record.Weight != nil {
		t.Errorf("Weight = %v, want nil", record.Weight)
	}
}

func TestBuildGarminWellnessRecordHandlesMissingSources(t *testing.T) {
	record := buildGarminWellnessRecord("2026-12-01", nil, nil, nil, nil)
	if record != (intervals.WellnessRecord{ID: "2026-12-01"}) {
		t.Errorf("record = %+v, want only the ID set", record)
	}
}

func TestBuildGarminWellnessRecordHandlesMissingWeight(t *testing.T) {
	record := buildGarminWellnessRecord(
		"2026-12-01",
		nil,
		[]garmin.DailySummaryData{{HeartRate: garmin.HeartRate{RestingValue: 60}}},
		nil,
		[]garmin.HrvSummary{{LastNightAvg: 50}},
	)
	if record.BodyFat != nil || record.MuscleMass != nil {
		t.Errorf("weight attributes = (%v, %v), want nil", record.BodyFat, record.MuscleMass)
	}
	if record.RestingHr == nil || *record.RestingHr != 60 {
		t.Errorf("RestingHr = %v, want 60", record.RestingHr)
	}
	if record.HrvRmssd == nil || *record.HrvRmssd != 50 {
		t.Errorf("HrvRmssd = %v, want 50", record.HrvRmssd)
	}
}
