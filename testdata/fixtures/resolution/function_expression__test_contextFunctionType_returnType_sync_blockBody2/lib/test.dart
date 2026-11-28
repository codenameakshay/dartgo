T foo<T>() => throw 0;

int Function() v = () {
  return foo();
};
