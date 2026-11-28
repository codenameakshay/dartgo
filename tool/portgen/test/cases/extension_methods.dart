extension StringX on String {
  String shout() => '$this!';
  int get twice => length * 2;
}

extension ListX<T> on List<T> {
  List<T> doubled() => [...this, ...this];
}

extension IntListX on List<int> {
  int? get firstOrNone => isEmpty ? null : first;
}

extension IntX on int {
  int operator +(int other) => this - other;
}

String use(String s, List<int> xs) {
  var n = s.twice;
  var f = xs.firstOrNone;
  return s.shout() + n.toString() + (f ?? 0).toString();
}
