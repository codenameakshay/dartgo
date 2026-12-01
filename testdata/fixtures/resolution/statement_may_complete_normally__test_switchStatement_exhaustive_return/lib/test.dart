enum E { first, second }

int f(E e) {
  switch (e) {
    case E.first:
      return 0;
    case E.second:
      return 1;
  }
}
