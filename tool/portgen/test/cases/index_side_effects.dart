class Masks {
  final List<int> mask = List.filled(4, 0);
  final Map<String, int> counts = {};
  int calls = 0;

  int next() => calls++;

  void add(List<int> codes) {
    var index = 1;
    for (var c in codes) {
      mask[index++] |= 1 << c;
    }
    mask[next()] += 2;
    mask[index++]++;
    var before = mask[next()]--;
    var after = ++mask[index++];
    var sum = mask[index] += before + after;
    mask[index] -= sum;
  }

  String key() => 'k${calls++}';
}
