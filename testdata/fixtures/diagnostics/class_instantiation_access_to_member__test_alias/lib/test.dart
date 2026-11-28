class A<T> {
  int i = 1;
}

typedef TA<T> = A<T>;

var x = TA<int>.i;
