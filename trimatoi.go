package piscine

// TrimAtoi extracts all digit characters from a string and converts them to an integer.
// It respects a minus sign (-) ONLY if it appears BEFORE any digits are encountered.
// Returns 0 if no digits are found or for invalid input.
//
// ALGORITHM OVERVIEW:
// 1. Scan through each character in the string
// 2. Track if we've found any digits yet (foundDigit flag)
// 3. If we see '-' BEFORE finding any digits, mark result as negative
// 4. If we see a digit, extract it and build the number progressively
// 5. Ignore all other characters (letters, spaces, symbols, etc.)
// 6. Apply the negative sign at the end if needed
//
// TIME COMPLEXITY: O(n) where n is the length of the string
// SPACE COMPLEXITY: O(1) - uses only fixed variables

func TrimAtoi(s string) int {
	// ==================================================================
	// STEP 1: INITIALIZE VARIABLES
	// ==================================================================

	// result: Accumulates the numeric value as we process digits
	// Starts at 0 and grows with each digit we find
	result := 0

	// isNegative: Boolean flag to track if the result should be negative
	// Set to true ONLY if '-' appears before any digits
	// Remains false for positive numbers or if '-' appears after digits
	isNegative := false

	// foundDigit: Boolean flag to track if we've encountered at least one digit
	// This is CRITICAL for determining if '-' should affect the sign
	// Also used to determine if we should return 0 (no digits found)
	foundDigit := false

	// ==================================================================
	// STEP 2: ITERATE THROUGH EACH CHARACTER
	// ==================================================================
	// Using 'range' on a string gives us individual runes (Unicode characters)
	// The underscore (_) ignores the index since we don't need it

	for _, char := range s {

		// ==============================================================
		// STEP 2A: CHECK IF CHARACTER IS A DIGIT (0-9)
		// ==============================================================
		// In Unicode/ASCII:
		//   '0' has value 48
		//   '1' has value 49
		//   ...
		//   '9' has value 57
		// So any character with value between 48-57 is a digit

		if char >= '0' && char <= '9' {

			// ----------------------------------------------------------
			// CONVERT CHARACTER TO NUMERIC VALUE
			// ----------------------------------------------------------
			// By subtracting '0' from any digit character, we get its numeric value
			// Examples:
			//   '5' - '0' = 53 - 48 = 5
			//   '0' - '0' = 48 - 48 = 0
			//   '9' - '0' = 57 - 48 = 9
			// This works because digit characters are consecutive in ASCII/Unicode

			digit := int(char - '0')

			// ----------------------------------------------------------
			// BUILD THE NUMBER PROGRESSIVELY
			// ----------------------------------------------------------
			// This is the CORE ALGORITHM for converting string digits to integer
			//
			// MATHEMATICAL EXPLANATION:
			// When we read "123", we process it left to right:
			//   - See '1': result = 0 * 10 + 1 = 1
			//   - See '2': result = 1 * 10 + 2 = 12
			//   - See '3': result = 12 * 10 + 3 = 123
			//
			// WHY MULTIPLY BY 10?
			// Because we use base-10 (decimal) number system:
			//   123 = 1×100 + 2×10 + 3×1
			//       = 1×10² + 2×10¹ + 3×10⁰
			//
			// Each new digit shifts existing digits one position left (multiply by 10)
			// Then we add the new digit in the ones place
			//
			// DETAILED EXAMPLE for "4567":
			//   Start: result = 0
			//
			//   Process '4':
			//     result = 0 * 10 + 4 = 4
			//     (Number is now 4)
			//
			//   Process '5':
			//     result = 4 * 10 + 5 = 45
			//     (4 shifts to tens place, 5 in ones place)
			//
			//   Process '6':
			//     result = 45 * 10 + 6 = 456
			//     (45 shifts left, 6 in ones place)
			//
			//   Process '7':
			//     result = 456 * 10 + 7 = 4567
			//     (456 shifts left, 7 in ones place)
			//
			// VISUAL REPRESENTATION:
			//   Position:  [thousands] [hundreds] [tens] [ones]
			//   "4567"  →     4          5         6      7
			//
			// This is equivalent to:
			//   4567 = (((4) * 10 + 5) * 10 + 6) * 10 + 7

			result = result*10 + digit

			// ----------------------------------------------------------
			// MARK THAT WE FOUND AT LEAST ONE DIGIT
			// ----------------------------------------------------------
			// This flag is crucial for two reasons:
			// 1. It prevents '-' signs after digits from making result negative
			// 2. It helps us distinguish "no digits found" from "found zero"
			//    (e.g., "000" should return 0, "abc" should also return 0)

			foundDigit = true

		} else if char == '-' && !foundDigit {

			// ==============================================================
			// STEP 2B: HANDLE MINUS SIGN (ONLY BEFORE DIGITS)
			// ==============================================================

			// CRITICAL CONDITION BREAKDOWN:
			//   char == '-'      : Current character is a minus sign
			//   &&               : AND (both conditions must be true)
			//   !foundDigit      : We haven't found any digits yet
			//
			// WHY THE !foundDigit CHECK?
			// This ensures minus ONLY affects sign if it appears BEFORE digits
			//
			// EXAMPLES:
			//   "-123"    : '-' found first, !foundDigit is true  → NEGATIVE
			//   "12-3"    : '-' found after '1','2', !foundDigit is false → IGNORE
			//   "abc-123" : '-' found before digits, !foundDigit is true  → NEGATIVE
			//   "12-3-4"  : First '-' ignored (digits found), second also ignored
			//
			// BOOLEAN LOGIC TABLE:
			//   foundDigit | !foundDigit | char=='-' | Condition Result | Action
			//   -----------|-------------|-----------|------------------|----------------
			//   false      | true        | true      | TRUE             | Set isNegative
			//   true       | false       | true      | FALSE            | Ignore minus
			//   false      | true        | false     | FALSE            | Not minus anyway
			//   true       | false       | false     | FALSE            | Not minus anyway
			//
			// TIMELINE EXAMPLE for "abc-123":
			//   char='a': foundDigit=false, not minus → ignored
			//   char='b': foundDigit=false, not minus → ignored
			//   char='c': foundDigit=false, not minus → ignored
			//   char='-': foundDigit=false, IS minus, !foundDigit=TRUE → SET NEGATIVE
			//   char='1': Process digit, foundDigit becomes true
			//   char='2': Process digit
			//   char='3': Process digit
			//   Result: -123
			//
			// TIMELINE EXAMPLE for "12-3":
			//   char='1': Process digit, foundDigit becomes true
			//   char='2': Process digit
			//   char='-': foundDigit=true, IS minus, !foundDigit=FALSE → IGNORED
			//   char='3': Process digit
			//   Result: 123 (positive because minus came after digits)

			isNegative = true

			// NOTE: We don't set foundDigit here because '-' is not a digit
			// This allows multiple minuses before digits (though tests say only one)
		}

		// ==============================================================
		// STEP 2C: IGNORE ALL OTHER CHARACTERS
		// ==============================================================
		// Characters that reach here are:
		//   - Letters (a-z, A-Z)
		//   - Spaces (' ', '\t', '\n')
		//   - Plus signs ('+')
		//   - Punctuation ('.', ',', '!', '?', etc.)
		//   - Other symbols ('@', '#', '$', '%', '&', '*', etc.)
		//   - Minus signs that appear AFTER digits
		//
		// These are ALL silently ignored - we don't increment anything,
		// we just move to the next character
		//
		// EXAMPLES OF IGNORED CHARACTERS:
		//   "str123"  : 's', 't', 'r' ignored → extract 123
		//   "12 34"   : space ignored → extract 1234
		//   "12.34"   : period ignored → extract 1234
		//   "12+34"   : plus ignored → extract 1234
		//   "12-34"   : minus ignored (after digits) → extract 1234
	}

	// ==================================================================
	// STEP 3: HANDLE EDGE CASE - NO DIGITS FOUND
	// ==================================================================
	// If we never found any digits, return 0
	// This handles cases like:
	//   "Hello World!"  : No digits → return 0
	//   ""              : Empty string → return 0
	//   "---"           : Only minuses → return 0
	//   "abc"           : Only letters → return 0
	//
	// WHY THIS CHECK IS IMPORTANT:
	// Without this, "000" and "abc" would both return 0,
	// but we can't distinguish between them
	// With this check, we explicitly return 0 for invalid input
	//
	// Note: "000" will have foundDigit=true and result=0, so returns 0 correctly
	//       "abc" will have foundDigit=false, so explicitly returns 0

	if !foundDigit {
		return 0
	}

	// ==================================================================
	// STEP 4: APPLY NEGATIVE SIGN IF NEEDED
	// ==================================================================
	// If we encountered a minus sign before any digits,
	// isNegative will be true, so we negate the result
	//
	// EXAMPLES:
	//   "-123"    : isNegative=true, result=123 → return -123
	//   "123"     : isNegative=false, result=123 → return 123
	//   "abc-123" : isNegative=true, result=123 → return -123
	//   "12-3"    : isNegative=false, result=123 → return 123
	//
	// MATHEMATICAL NOTE:
	// In Go (and most languages), -0 equals 0, so:
	//   "-000" : isNegative=true, result=0 → return -0 which equals 0
	//
	// INTEGER NEGATION:
	// -x in binary (two's complement):
	//   For x=5 (binary: 00000101)
	//   -x=-5 (binary: 11111011)
	// But we don't need to worry about this - Go handles it automatically

	if isNegative {
		result = -result
	}

	// ==================================================================
	// STEP 5: RETURN THE FINAL RESULT
	// ==================================================================
	// At this point:
	//   - result contains all digits extracted from the string
	//   - Sign has been applied if needed
	//   - We've handled the edge case of no digits found

	return result
}

// ==================================================================
// COMPLETE WALKTHROUGH EXAMPLES
// ==================================================================

// EXAMPLE 1: "12345"
// Iteration 1: char='1', digit=1, result=0*10+1=1, foundDigit=true
// Iteration 2: char='2', digit=2, result=1*10+2=12, foundDigit=true
// Iteration 3: char='3', digit=3, result=12*10+3=123, foundDigit=true
// Iteration 4: char='4', digit=4, result=123*10+4=1234, foundDigit=true
// Iteration 5: char='5', digit=5, result=1234*10+5=12345, foundDigit=true
// foundDigit=true, isNegative=false → return 12345

// EXAMPLE 2: "str123ing45"
// Iteration 1: char='s', not digit, not minus → ignore
// Iteration 2: char='t', not digit, not minus → ignore
// Iteration 3: char='r', not digit, not minus → ignore
// Iteration 4: char='1', digit=1, result=0*10+1=1, foundDigit=true
// Iteration 5: char='2', digit=2, result=1*10+2=12, foundDigit=true
// Iteration 6: char='3', digit=3, result=12*10+3=123, foundDigit=true
// Iteration 7: char='i', not digit, not minus → ignore
// Iteration 8: char='n', not digit, not minus → ignore
// Iteration 9: char='g', not digit, not minus → ignore
// Iteration 10: char='4', digit=4, result=123*10+4=1234, foundDigit=true
// Iteration 11: char='5', digit=5, result=1234*10+5=12345, foundDigit=true
// foundDigit=true, isNegative=false → return 12345

// EXAMPLE 3: "Hello World!"
// All characters are non-digits and non-minus (or minus after digits)
// foundDigit remains false
// Return 0 (no digits found)

// EXAMPLE 4: "sd-x1fa2W3s4"
// Iteration 1: char='s', ignore
// Iteration 2: char='d', ignore
// Iteration 3: char='-', foundDigit=false → isNegative=true
// Iteration 4: char='x', ignore
// Iteration 5: char='1', digit=1, result=1, foundDigit=true
// Iteration 6: char='f', ignore
// Iteration 7: char='a', ignore
// Iteration 8: char='2', digit=2, result=12, foundDigit=true
// Iteration 9: char='W', ignore
// Iteration 10: char='3', digit=3, result=123, foundDigit=true
// Iteration 11: char='s', ignore
// Iteration 12: char='4', digit=4, result=1234, foundDigit=true
// foundDigit=true, isNegative=true → return -1234

// EXAMPLE 5: "sdx1-fa2W3s4"
// Iteration 1-3: 's','d','x' ignored
// Iteration 4: char='1', digit=1, result=1, foundDigit=true
// Iteration 5: char='-', foundDigit=true → IGNORED (minus after digit)
// Iterations 6-12: Extract remaining digits → result=1234
// foundDigit=true, isNegative=false → return 1234
