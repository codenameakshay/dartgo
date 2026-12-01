T identity<T>(T value) => value;
T Function<T>(T) makeFunction() => identity;

var x = makeFunction()<int>.call(0);
