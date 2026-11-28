int _next = 0;

class Node {
  final int id = _next++;
  List<int>? _cache;

  List<int> get values => _cache ??= <int>[id, id + 1];
}
