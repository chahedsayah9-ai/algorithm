ALGORITHM Sentence_Analyzer

VARIABLES
    ch : CHARACTER
    char_count : INTEGER := 0
    word_count : INTEGER := 1
    vowel_count : INTEGER := 0

BEGIN
    // Read the very first character to start the loop
    Write("Enter the first character of your sentence: ")
    Read(ch)

    // Loop continues until the character read is a period '.'
    WHILE (ch != '.') DO
        
        // 1. Count every character processed
        char_count := char_count + 1
        
        // 2. Count words by detecting spaces
        IF (ch == ' ') THEN
            word_count := word_count + 1
        END_IF
        
        // 3. Count vowels (checking both lowercase and uppercase)
        IF (ch == 'a' OR ch == 'e' OR ch == 'i' OR ch == 'o' OR ch == 'u' OR ch == 'y' OR
            ch == 'A' OR ch == 'E' OR ch == 'I' OR ch == 'O' OR ch == 'U' OR ch == 'Y') THEN
            vowel_count := vowel_count + 1
        END_IF
        
        // Read the next character in the sentence
        Read(ch)
        
    END_WHILE

    // The loop stops at the period '.', so we must add 1 final count for the period itself
    char_count := char_count + 1

    // Output the final results
    Write("Length of the sentence: ", char_count)
    Write("Number of words: ", word_count)
    Write("Number of vowels: ", vowel_count)

END
