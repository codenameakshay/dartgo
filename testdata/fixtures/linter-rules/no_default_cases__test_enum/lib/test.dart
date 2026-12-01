void f(E e) {
  switch(e) {
    case E.a :
      print('a');
      break;
    default:
      print('default');
  }
}

enum E {
  a, b, c;
}
