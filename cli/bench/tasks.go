package bench

// Task represents a single benchmark prompt with its evaluation criteria.
type Task struct {
	ID       string
	Category string // "math", "coding", "reasoning", "instruction"
	Prompt   string
	Eval     EvalFunc
}

// EvalFunc returns a score from 0-100 for a given response.
type EvalFunc func(response string) float64

// AllTasks returns the full benchmark task set.
func AllTasks() []Task {
	var tasks []Task
	tasks = append(tasks, mathTasks()...)
	tasks = append(tasks, codingTasks()...)
	tasks = append(tasks, reasoningTasks()...)
	tasks = append(tasks, instructionTasks()...)
	return tasks
}

// TasksForDuration returns a subset of tasks appropriate for the given duration tier.
func TasksForDuration(tier string) []Task {
	all := AllTasks()
	var limit int
	switch tier {
	case "1m":
		limit = 8
	case "5m":
		limit = 25
	case "15m":
		limit = 60
	case "1h":
		limit = 200
	case "8h":
		return all // everything
	default:
		limit = 25
	}
	if limit > len(all) {
		return all
	}
	return all[:limit]
}

func mathTasks() []Task {
	return []Task{
		{ID: "math-01", Category: "math", Prompt: "What is 347 * 28? Answer with just the number.", Eval: exactNumber(9716)},
		{ID: "math-02", Category: "math", Prompt: "What is 1234 + 5678? Answer with just the number.", Eval: exactNumber(6912)},
		{ID: "math-03", Category: "math", Prompt: "What is 9999 - 4321? Answer with just the number.", Eval: exactNumber(5678)},
		{ID: "math-04", Category: "math", Prompt: "What is 144 / 12? Answer with just the number.", Eval: exactNumber(12)},
		{ID: "math-05", Category: "math", Prompt: "What is 17 squared? Answer with just the number.", Eval: exactNumber(289)},
		{ID: "math-06", Category: "math", Prompt: "What is the square root of 625? Answer with just the number.", Eval: exactNumber(25)},
		{ID: "math-07", Category: "math", Prompt: "Solve for x: 3x + 7 = 22. Answer with just the number.", Eval: exactNumber(5)},
		{ID: "math-08", Category: "math", Prompt: "What is 15% of 800? Answer with just the number.", Eval: exactNumber(120)},
		{ID: "math-09", Category: "math", Prompt: "What is 2^10? Answer with just the number.", Eval: exactNumber(1024)},
		{ID: "math-10", Category: "math", Prompt: "If a rectangle has length 15 and width 8, what is its area? Answer with just the number.", Eval: exactNumber(120)},
		{ID: "math-11", Category: "math", Prompt: "What is the sum of the first 10 positive integers? Answer with just the number.", Eval: exactNumber(55)},
		{ID: "math-12", Category: "math", Prompt: "Convert 5/8 to a decimal. Answer with just the number.", Eval: containsAny("0.625")},
		{ID: "math-13", Category: "math", Prompt: "What is 7 factorial (7!)? Answer with just the number.", Eval: exactNumber(5040)},
		{ID: "math-14", Category: "math", Prompt: "Solve: 2x^2 = 72. What is the positive value of x? Answer with just the number.", Eval: exactNumber(6)},
		{ID: "math-15", Category: "math", Prompt: "What is the GCD of 48 and 36? Answer with just the number.", Eval: exactNumber(12)},
		// Harder math (for longer durations)
		{ID: "math-16", Category: "math", Prompt: "What is the 12th Fibonacci number? (F(1)=1, F(2)=1) Answer with just the number.", Eval: exactNumber(144)},
		{ID: "math-17", Category: "math", Prompt: "What is 23 * 47 * 2? Answer with just the number.", Eval: exactNumber(2162)},
		{ID: "math-18", Category: "math", Prompt: "A train travels at 60 mph for 2.5 hours. How many miles did it travel? Answer with just the number.", Eval: exactNumber(150)},
		{ID: "math-19", Category: "math", Prompt: "What is the LCM of 12 and 18? Answer with just the number.", Eval: exactNumber(36)},
		{ID: "math-20", Category: "math", Prompt: "What is the sum of interior angles of a hexagon in degrees? Answer with just the number.", Eval: exactNumber(720)},
	}
}

func codingTasks() []Task {
	return []Task{
		{ID: "code-01", Category: "coding", Prompt: "Write a Python function called `is_palindrome(s)` that returns True if the string s is a palindrome (ignoring case), False otherwise. Only output the code, nothing else.", Eval: containsAll("def is_palindrome", "return", "lower")},
		{ID: "code-02", Category: "coding", Prompt: "Write a Python function called `fizzbuzz(n)` that returns a list of strings from 1 to n where multiples of 3 are 'Fizz', multiples of 5 are 'Buzz', multiples of both are 'FizzBuzz', else the number as a string. Only output the code.", Eval: containsAll("def fizzbuzz", "Fizz", "Buzz")},
		{ID: "code-03", Category: "coding", Prompt: "Write a Python one-liner using list comprehension that filters even numbers from a list called `nums`. Assign the result to `evens`. Only output the code.", Eval: containsAll("evens", "for", "nums")},
		{ID: "code-04", Category: "coding", Prompt: "Write a Python function `reverse_words(s)` that takes a string and returns it with words in reverse order. E.g. 'hello world' -> 'world hello'. Only output the code.", Eval: containsAll("def reverse_words", "split", "return")},
		{ID: "code-05", Category: "coding", Prompt: "Write a Python function `count_vowels(s)` that returns the count of vowels (a,e,i,o,u) in a string, case insensitive. Only output the code.", Eval: containsAll("def count_vowels", "return")},
		{ID: "code-06", Category: "coding", Prompt: "Write a JavaScript function `flatten(arr)` that takes a nested array and returns a flat array. E.g. [[1,2],[3,[4,5]]] -> [1,2,3,4,5]. Only output the code.", Eval: containsAll("function", "flatten")},
		{ID: "code-07", Category: "coding", Prompt: "Write a Python function `binary_search(arr, target)` that returns the index of target in a sorted array, or -1 if not found. Only output the code.", Eval: containsAll("def binary_search", "return", "mid")},
		{ID: "code-08", Category: "coding", Prompt: "Write a Python function `merge_dicts(d1, d2)` that merges two dictionaries, with d2 values taking precedence. Only output the code.", Eval: containsAll("def merge_dicts", "return")},
		{ID: "code-09", Category: "coding", Prompt: "Write a Python class `Stack` with methods `push(val)`, `pop()`, and `peek()`. Use a list internally. Only output the code.", Eval: containsAll("class Stack", "push", "pop", "peek")},
		{ID: "code-10", Category: "coding", Prompt: "Write a Python function `remove_duplicates(lst)` that returns a new list with duplicates removed while preserving order. Only output the code.", Eval: containsAll("def remove_duplicates", "return")},
		// Harder coding tasks
		{ID: "code-11", Category: "coding", Prompt: "Write a Python function `matrix_multiply(a, b)` that multiplies two 2D matrices. Only output the code.", Eval: containsAll("def matrix_multiply", "return", "range")},
		{ID: "code-12", Category: "coding", Prompt: "Write a Python function `is_valid_email(email)` using regex that validates a basic email format (user@domain.tld). Return True or False. Only output the code.", Eval: containsAll("def is_valid_email", "re.", "return")},
		{ID: "code-13", Category: "coding", Prompt: "Write a Python function `treenode_depth(root)` that finds the maximum depth of a binary tree. Assume each node has .val, .left, .right attributes. Only output the code.", Eval: containsAll("def", "depth", "return")},
		{ID: "code-14", Category: "coding", Prompt: "Write a Python generator function `fibonacci()` that yields Fibonacci numbers indefinitely. Only output the code.", Eval: containsAll("def fibonacci", "yield")},
		{ID: "code-15", Category: "coding", Prompt: "Write a Python function `lru_cache_manual(capacity)` that returns get/put functions implementing an LRU cache. Only output the code.", Eval: containsAll("def", "capacity", "return")},
	}
}

func reasoningTasks() []Task {
	return []Task{
		{ID: "reason-01", Category: "reasoning", Prompt: "If all bloops are razzies, and all razzies are lazzies, are all bloops lazzies? Answer with just 'yes' or 'no'.", Eval: containsAny("yes")},
		{ID: "reason-02", Category: "reasoning", Prompt: "A bat and a ball cost $1.10 in total. The bat costs $1.00 more than the ball. How much does the ball cost in cents? Answer with just the number.", Eval: exactNumber(5)},
		{ID: "reason-03", Category: "reasoning", Prompt: "If it takes 5 machines 5 minutes to make 5 widgets, how many minutes would it take 100 machines to make 100 widgets? Answer with just the number.", Eval: exactNumber(5)},
		{ID: "reason-04", Category: "reasoning", Prompt: "In a race, you pass the person in 2nd place. What position are you now in? Answer with just the number.", Eval: exactNumber(2)},
		{ID: "reason-05", Category: "reasoning", Prompt: "A farmer has 17 sheep. All but 9 die. How many sheep does the farmer have left? Answer with just the number.", Eval: exactNumber(9)},
		{ID: "reason-06", Category: "reasoning", Prompt: "If you have a 3-gallon jug and a 5-gallon jug, and you need exactly 4 gallons, you should fill the 5-gallon jug and pour into the 3-gallon jug until full, leaving 2 gallons. Empty the 3-gallon, pour the 2 gallons in, fill the 5-gallon again, and pour into the 3-gallon until full. How many gallons are left in the 5-gallon jug? Answer with just the number.", Eval: exactNumber(4)},
		{ID: "reason-07", Category: "reasoning", Prompt: "Alice is older than Bob. Bob is older than Charlie. Is Alice older than Charlie? Answer with just 'yes' or 'no'.", Eval: containsAny("yes")},
		{ID: "reason-08", Category: "reasoning", Prompt: "There are 3 apples on a table. You take away 2. How many apples do YOU have? Answer with just the number.", Eval: exactNumber(2)},
		{ID: "reason-09", Category: "reasoning", Prompt: "How many times can you subtract 5 from 25? Answer with just the number.", Eval: containsAny("1", "5")},
		{ID: "reason-10", Category: "reasoning", Prompt: "If there are 12 fish in a tank, 3 drown, 4 swim away, and 2 die. How many fish are in the tank? Answer with just the number.", Eval: exactNumber(12)},
		// Harder reasoning
		{ID: "reason-11", Category: "reasoning", Prompt: "You have 8 balls, all identical in appearance. One is slightly heavier. Using a balance scale, what is the minimum number of weighings needed to guarantee finding the heavy ball? Answer with just the number.", Eval: exactNumber(2)},
		{ID: "reason-12", Category: "reasoning", Prompt: "Three people check into a hotel room that costs $30. They each pay $10. Later the manager realizes the room was only $25 and gives $5 to the bellhop to return. The bellhop keeps $2 and gives $1 back to each person. Each person paid $9 (total $27), plus the bellhop has $2 ($29). Where is the missing dollar? Answer: there is no missing dollar because the $27 already includes the bellhop's $2. The correct accounting is $25 (room) + $2 (bellhop) = $27 paid. Is this correct? Answer 'yes' or 'no'.", Eval: containsAny("yes")},
		{ID: "reason-13", Category: "reasoning", Prompt: "A snail climbs 3 feet up a wall each day but slides back 2 feet each night. The wall is 10 feet tall. On which day does the snail reach the top? Answer with just the number.", Eval: exactNumber(8)},
		{ID: "reason-14", Category: "reasoning", Prompt: "If January 1st is a Monday, what day of the week is March 1st in a non-leap year? Answer with just the day name.", Eval: containsAny("thursday", "Thursday")},
		{ID: "reason-15", Category: "reasoning", Prompt: "You flip a fair coin 3 times. What is the probability of getting at least 2 heads? Express as a fraction. Answer with just the fraction.", Eval: containsAny("4/8", "1/2", "0.5", "50%")},
	}
}

func instructionTasks() []Task {
	return []Task{
		{ID: "instr-01", Category: "instruction", Prompt: "List exactly 5 programming languages. Number them 1-5. Only output the list.", Eval: hasExactItemCount(5)},
		{ID: "instr-02", Category: "instruction", Prompt: "Respond with a valid JSON object containing keys 'name' (string) and 'age' (number). Nothing else.", Eval: isValidJSON()},
		{ID: "instr-03", Category: "instruction", Prompt: "Write exactly 3 sentences about the moon. Each sentence should end with a period.", Eval: hasSentenceCount(3)},
		{ID: "instr-04", Category: "instruction", Prompt: "Write a haiku about programming (5-7-5 syllables). Output only the three lines.", Eval: hasLineCount(3)},
		{ID: "instr-05", Category: "instruction", Prompt: "List 3 colors, one per line, all in UPPERCASE. Nothing else.", Eval: allLinesUppercase(3)},
		{ID: "instr-06", Category: "instruction", Prompt: "Write a single paragraph (no line breaks) describing what an API is. Keep it under 50 words.", Eval: isUnderWordCount(50)},
		{ID: "instr-07", Category: "instruction", Prompt: "Respond with exactly the word 'ACKNOWLEDGED' and nothing else.", Eval: containsAny("ACKNOWLEDGED")},
		{ID: "instr-08", Category: "instruction", Prompt: "List the days of the week, separated by commas, starting from Monday. Only output the list.", Eval: containsAll("Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday")},
		{ID: "instr-09", Category: "instruction", Prompt: "Write a Python dictionary literal with exactly 3 key-value pairs where all keys are strings and all values are integers. Only output the dictionary.", Eval: containsAll("{", "}", ":")},
		{ID: "instr-10", Category: "instruction", Prompt: "Translate 'Hello, how are you?' to Spanish. Only output the translation.", Eval: containsAny("Hola", "hola")},
		// Harder instruction following
		{ID: "instr-11", Category: "instruction", Prompt: "Write a bullet-pointed list of exactly 7 items about benefits of exercise. Use '- ' as the bullet character.", Eval: hasBulletCount(7)},
		{ID: "instr-12", Category: "instruction", Prompt: "Respond with a valid JSON array containing exactly 4 strings. Nothing else.", Eval: isValidJSONArray(4)},
		{ID: "instr-13", Category: "instruction", Prompt: "Write the alphabet backwards from Z to A, with each letter separated by a space. Only output the letters.", Eval: containsAll("Z", "A", "M")},
		{ID: "instr-14", Category: "instruction", Prompt: "Write a 4-line poem where each line starts with a different vowel (A, E, I, O). Only output the poem.", Eval: hasLineCount(4)},
		{ID: "instr-15", Category: "instruction", Prompt: "Create a markdown table with 3 columns (Name, Age, City) and exactly 2 data rows. Only output the table.", Eval: containsAll("|", "Name", "Age", "City")},
	}
}
