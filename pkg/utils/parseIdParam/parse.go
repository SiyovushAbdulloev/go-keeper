package parseIdParam

import "strconv"

func ParseIDParam(s string) (int64, error) { return strconv.ParseInt(s, 10, 64) }
