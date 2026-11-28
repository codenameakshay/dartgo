class Pair {
  int swap(int a, int b) {
    (a, b) = (b, a);
    return a - b;
  }
}
