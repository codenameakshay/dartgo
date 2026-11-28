// Reference YAML trees from package:yaml's loadYamlNode.
//
//   dart run bin/yaml.dart <file>...
import 'dart:io';

import 'package:dartgo_oracle/yaml_dump.dart';

void main(List<String> args) => stdout.write(dumpYamlFiles(args));
