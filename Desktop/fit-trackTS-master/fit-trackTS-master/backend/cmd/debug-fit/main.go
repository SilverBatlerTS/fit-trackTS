package main

import (
	"bytes"
	"fmt"
	"os"

	fit "github.com/tormoder/fit"
)

func main() {
	filePath := "c:/Users/Silvart/Desktop/fit-track2/data/uploads/test_activity.fit"
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	f, err := fit.Decode(bytes.NewReader(data))
	if err != nil {
		fmt.Printf("Error decoding FIT: %v\n", err)
		return
	}

	act, err := f.Activity()
	if err != nil {
		fmt.Printf("Error getting activity: %v\n", err)
		return
	}

	fmt.Printf("Activity found: %v\n", act != nil)
	if act != nil {
		fmt.Printf("Number of records: %d\n", len(act.Records))
		fmt.Printf("Number of sessions: %d\n", len(act.Sessions))

		if len(act.Records) > 0 {
			fmt.Printf("\nFirst record:\n")
			r := act.Records[0]
			fmt.Printf("  PositionLat: %v (invalid: %v)\n", r.PositionLat, r.PositionLat.Invalid())
			fmt.Printf("  PositionLong: %v (invalid: %v)\n", r.PositionLong, r.PositionLong.Invalid())
		}

		if len(act.Sessions) > 0 {
			s := act.Sessions[0]
			fmt.Printf("\nFirst session:\n")
			fmt.Printf("  Sport: %v\n", s.Sport)
			fmt.Printf("  SubSport: %v\n", s.SubSport)
			fmt.Printf("  TotalDistance: %v\n", s.TotalDistance)
			fmt.Printf("  TotalElapsedTime: %v\n", s.TotalElapsedTime)
			fmt.Printf("  StartTime: %v\n", s.StartTime)
		}
	}
}
