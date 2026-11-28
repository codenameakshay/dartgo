void f<T extends R>(T o) {
  if (o case T(value: var value)) {}
}

typedef R = ({int value});
