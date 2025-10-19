package merge

// Merge merges src into dst recursively
// src values override dst values
func Merge(dst, src map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// Copy all dst values
	for k, v := range dst {
		result[k] = v
	}

	// Merge src values
	for k, srcVal := range src {
		if dstVal, exists := result[k]; exists {
			// Both are maps - merge recursively
			dstMap, dstIsMap := dstVal.(map[string]interface{})
			srcMap, srcIsMap := srcVal.(map[string]interface{})

			if dstIsMap && srcIsMap {
				result[k] = Merge(dstMap, srcMap)
				continue
			}
		}

		// Override with src value
		result[k] = srcVal
	}

	return result
}

// MergeMany merges multiple maps in order
// Later maps override earlier maps
func MergeMany(maps ...map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for _, m := range maps {
		result = Merge(result, m)
	}

	return result
}
