class C {
  T id<T>(T value) => value;
}

var receiver = C();
var x = receiver.id(0);
