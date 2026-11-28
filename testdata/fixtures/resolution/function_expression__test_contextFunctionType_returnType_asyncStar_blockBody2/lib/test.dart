T foo<T>() => throw 0;

Stream<int> Function() v = () async* {
  yield foo();
};
