List<int> appendToBucket(Map<String, List<int>> Function() buckets,
    String Function() key, int value) {
  buckets().putIfAbsent(key(), () => []).add(value);
  return buckets().values.single;
}

int appendToLocalBucket(String key, int value) {
  final map = <String, List<int>>{};
  map.putIfAbsent(key, () => []).addAll([value]);
  return map[key]!.single;
}

void appendToIndexedBucket(Map<String, List<int>> Function() buckets,
    String Function() key, int value) {
  (buckets()[key()] ??= []).add(value);
}
