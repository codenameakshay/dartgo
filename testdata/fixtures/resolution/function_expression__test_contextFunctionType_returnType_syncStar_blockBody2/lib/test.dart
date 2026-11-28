T foo<T>() => throw 0;

Iterable<int> Function() v = () sync* {
  yield foo();
};
