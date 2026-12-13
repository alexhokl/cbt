import 'package:cbt/widgets/settings_page.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_helper/config.dart' as helper;
import 'package:flutter_helper/testing.dart';
import 'package:flutter_test/flutter_test.dart';

import 'challenge_page_test.dart' show wrap;

void main() {
  group('BackendConfig.fromUrl', () {
    test('defaults an unparseable value to localhost:8080', () {
      final config = BackendConfig.fromUrl('');

      expect(config.host, 'localhost');
      expect(config.port, 8080);
    });

    test('resolves a bare https address to port 443', () {
      final config = BackendConfig.fromUrl('https://cbt.some-name.ts.net');

      expect(config.host, 'cbt.some-name.ts.net');
      expect(config.port, 443);
    });

    test('resolves a bare http address to port 8080', () {
      final config = BackendConfig.fromUrl('http://localhost');

      expect(config.host, 'localhost');
      expect(config.port, 8080);
    });

    test('resolves a schemeless address to port 8080, matching local dev',
        () {
      final config = BackendConfig.fromUrl('localhost');

      expect(config.host, 'localhost');
      expect(config.port, 8080);
    });

    test('an explicit port always wins over the scheme default', () {
      final https = BackendConfig.fromUrl('https://cbt.some-name.ts.net:8443');
      final http = BackendConfig.fromUrl('http://localhost:9090');

      expect(https.port, 8443);
      expect(http.port, 9090);
    });
  });
  group('BackendConfig.load', () {
    setUp(setUpInMemoryPrefs);

    test('uses the tailnet default until an address is saved', () async {
      final config = await BackendConfig.load();

      expect(config.host, 'cbt.some-name.ts.net');
      expect(config.port, 443);
    });

    test('builds a service for the saved address', () async {
      await helper.BackendConfig.save('http://localhost:9090');

      final service = await BackendConfig.buildService();
      addTearDown(service.shutdown);

      expect(service.host, 'localhost');
      expect(service.port, 9090);
      expect(service.requireSecureConnection(), isFalse);
    });
  });

  group('SettingsPage', () {
    testWidgets('shows the default address and saves an edit', (tester) async {
      setUpInMemoryPrefs();

      await tester.pumpWidget(wrap(const SettingsPage()));
      await tester.pumpAndSettle();

      expect(find.text('Settings'), findsOneWidget);
      expect(
        find.widgetWithText(TextField, SettingsPage.defaultBackendUrl),
        findsOneWidget,
      );
      // How records are stored is stated, not left to be guessed.
      expect(
        find.text(
          'Records are stored on your server and are not encrypted at rest.',
        ),
        findsOneWidget,
      );
      // A local build has no commit to report.
      expect(find.text('Version'), findsNothing);

      await tester.enterText(
        find.byType(TextField),
        '  https://cbt.other-name.ts.net  ',
      );
      await tester.pumpAndSettle();

      expect(
        await helper.BackendConfig.loadUrl(defaultUrl: ''),
        'https://cbt.other-name.ts.net',
      );
    });

    testWidgets('shows a saved address', (tester) async {
      setUpInMemoryPrefs({SettingsPage.backendUrlKey: 'http://localhost:8080'});

      await tester.pumpWidget(wrap(const SettingsPage()));
      await tester.pumpAndSettle();

      expect(
        find.widgetWithText(TextField, 'http://localhost:8080'),
        findsOneWidget,
      );
    });
  });
}
