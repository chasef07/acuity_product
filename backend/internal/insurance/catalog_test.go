package insurance_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/chasef07/acuity_product/backend/internal/insurance"
)

func syntheticCatalog() insurance.Catalog {
	row := func(plan string) insurance.TableRow {
		return insurance.TableRow{PlanID: plan, Doctors: map[string]string{"Dr. Example": "yes"}, BeforeBooking: "none", OnlyOffices: []string{}}
	}
	plan := func(id string) insurance.RegionPlan {
		return insurance.RegionPlan{ID: id, Label: "Synthetic " + id, Family: "Synthetic", Coverage: "medical", CarrierID: "car00001", Aliases: []string{"Synthetic alias"}}
	}
	return insurance.Catalog{
		Carriers: []insurance.Carrier{{ID: "car00001", Code: "SYN01", Name: "SYNTHETIC CARRIER"}},
		Regions: []insurance.Region{
			{ID: "south_florida", Plans: []insurance.RegionPlan{plan("south-hmo")}, Tables: []insurance.OfficeTable{
				{ID: "doctors", Offices: []string{"hollywood", "sweetwater", "north_miami_beach_optical"}, Doctors: []string{"Dr. Example"}, Rows: []insurance.TableRow{row("south-hmo")}},
			}},
			{ID: "spring_hill_crystal_river", Plans: []insurance.RegionPlan{plan("north-hmo"), plan("north-ppo")}, Tables: []insurance.OfficeTable{
				{ID: "crystal_river", Offices: []string{"crystal_river"}, Doctors: []string{"Dr. Example"}, Rows: []insurance.TableRow{row("north-hmo")}},
				{ID: "spring_hill", Offices: []string{"spring_hill"}, Doctors: []string{"Dr. Example"}, Rows: []insurance.TableRow{row("north-hmo"), row("north-ppo")}},
			}},
		},
	}
}

func TestTouchedOfficesFollowWhatEachOfficeServes(t *testing.T) {
	everyOffice := []string{"crystal_river", "hollywood", "north_miami_beach_optical", "spring_hill", "sweetwater"}
	for _, tc := range []struct {
		name   string
		change func(*insurance.Catalog)
		want   []string
	}{
		{"no change touches nothing", func(*insurance.Catalog) {}, []string{}},
		{"a shared South Florida plan alias touches every South Florida office", func(c *insurance.Catalog) {
			c.Regions[0].Plans[0].Aliases = append(c.Regions[0].Plans[0].Aliases, "Another alias")
		}, []string{"hollywood", "north_miami_beach_optical", "sweetwater"}},
		{"removing a plan only Spring Hill lists touches only Spring Hill", func(c *insurance.Catalog) {
			c.Regions[1].Plans = c.Regions[1].Plans[:1]
			c.Regions[1].Tables[1].Rows = c.Regions[1].Tables[1].Rows[:1]
		}, []string{"spring_hill"}},
		{"a region plan no table lists touches no office", func(c *insurance.Catalog) {
			c.Regions[1].Plans = append(c.Regions[1].Plans, insurance.RegionPlan{ID: "north-unlisted", Aliases: []string{}})
		}, []string{}},
		{"a Crystal River table row touches only Crystal River", func(c *insurance.Catalog) {
			c.Regions[1].Tables[0].Rows[0].Doctors["Dr. Example"] = "pending"
		}, []string{"crystal_river"}},
		{"a carrier change touches every office", func(c *insurance.Catalog) {
			c.Carriers[0].Name = "RENAMED CARRIER"
		}, everyOffice},
		{"adding an office to a table touches it and the offices it joins", func(c *insurance.Catalog) {
			c.Regions[1].Tables[0].Offices = append(c.Regions[1].Tables[0].Offices, "inverness")
		}, []string{"crystal_river", "inverness"}},
		{"dropping an office from every table touches it and its former table", func(c *insurance.Catalog) {
			c.Regions[0].Tables[0].Offices = []string{"hollywood", "sweetwater"}
		}, []string{"hollywood", "north_miami_beach_optical", "sweetwater"}},
		{"reordering regions changes no office", func(c *insurance.Catalog) {
			c.Regions[0], c.Regions[1] = c.Regions[1], c.Regions[0]
		}, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after := syntheticCatalog()
			tc.change(&after)
			if got := insurance.TouchedOffices(syntheticCatalog(), after); !slices.Equal(got, tc.want) {
				t.Fatalf("touched = %v, want %v", got, tc.want)
			}
			if got := insurance.TouchedOffices(after, syntheticCatalog()); !slices.Equal(got, tc.want) {
				t.Fatalf("reverting touched = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCatalogParsingRejectsUnknownFieldsAndTrailingDocuments(t *testing.T) {
	for _, body := range []string{
		`{"carriers":[],"regions":[],"plans":[]}`,
		`{"carriers":[],"regions":[{"id":"r","plans":[{"id":"p","label":"P","family":"F","coverage":"medical","carrierCode":"X","carrierId":"","selfPay":false,"aliases":[]}],"tables":[]}]}`,
		`{"carriers":[],"regions":[{"id":"r","plans":[],"tables":[{"id":"t","offices":[],"doctors":[],"rows":[{"planId":"p","doctors":{},"requires":[],"onlyOffices":[],"notice":"","note":""}]}]}]}`,
		`{"carriers":[],"regions":[{"id":"r","plans":[],"tables":[{"id":"t","offices":[],"doctors":[],"rows":[{"planId":"p","doctors":{},"beforeBooking":"none","onlyOffices":[],"notice":"","patientId":"x"}]}]}]}`,
		`{"carriers":[],"regions":[]} {}`,
		`not json`,
	} {
		if _, err := insurance.ParseCatalog([]byte(body)); !errors.Is(err, insurance.ErrInvalidInput) {
			t.Errorf("ParseCatalog(%s) error = %v, want invalid input", body, err)
		}
	}
}
