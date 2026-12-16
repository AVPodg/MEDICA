module github.com/AVPodg/MEDICA/tests

go 1.25.0

require github.com/lib/pq v1.12.3

require github.com/AVPodg/MEDICA/db v0.0.0

replace github.com/AVPodg/MEDICA/db => ../db
