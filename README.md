# management

https://improneuf.github.io/management/

## Member workshops

Run `go run .` from `src/member-workshops`. Uses the existing service account key
in `src/show-program` and Google Sheet `1YSMO-AS_A_N8Zvn6dscxgJVwJZtICTLy3unhdXmQ4_g`,
tab `Spring 2026`. Columns C (Date), D (Theme), E (Facilitator), H (Room) are used.
Checkboxes and Time are ignored. Undated rows, empty themes, and incomplete workshops
are skipped. Other invalid dates fail generation with the row number.
Dates like `19.1` use 2026, the selected season's year. Dates order the gallery;
they do not appear on banners. The supplied canvas is kept at 1920×1080.
The existing hourly workflow publishes `output` images and gallery at
https://improneuf.github.io/management/member-workshops/.


# Generate workshop banners

# Step 1: Generate HTML files in open-workshops root
cd src/open-workshops
go run main.go
# Creates: workshop-1-Emotional-Whirlwinds.html, workshop-2-Building-a-Universe.html, etc.

# Step 2: Convert to PNG and save in output directory
cd ../html-to-png
go run convert-workshops.go
# Creates: open-workshops/output/workshop-1-Emotional-Whirlwinds-fb.jpg, etc.
