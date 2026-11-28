T foo<T>() => throw 0;

Object? Function() v = () async {
  return foo();
};
