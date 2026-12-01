T identity<T>(T value) => value;
T Function<T>(T) makeFunction() => identity;

var f = makeFunction()<int>;
