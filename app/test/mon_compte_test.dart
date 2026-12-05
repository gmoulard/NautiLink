import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show setPhone;

/// « Mon compte » de l'application mobile (D-239) : adresse e-mail affichée,
/// nom modifiable, même « Langue » que dans « Paramètres » (RG-PRM-03), case
/// du lien public (RG-PAR-15) et « Supprimer mon compte » (RG-CPT-14).
void main() {
  Future<(FauxServeurNautiLink, StockageSession)> ouvrir(
    WidgetTester tester,
    Locale locale,
  ) async {
    SharedPreferences.setMockInitialValues({});
    tester.platformDispatcher.localeTestValue = locale;
    tester.platformDispatcher.localesTestValue = [locale];
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    final serveur = FauxServeurNautiLink()
      ..navigationEnCours = false
      ..emailVerifie = false;
    setPhone(tester);
    final session = await tester.runAsync(StockageSession.ouvrir);
    await tester.pumpWidget(
      NautiLinkApp(
        depot: serveur.depot(session!, BaseMemoire()),
        langueDuTelephone: true,
      ),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('login-email')),
      'marin@example.org',
    );
    await tester.enterText(
      find.byKey(const Key('login-password')),
      'secret123',
    );
    await tester.tap(find.byType(FilledButton).first);
    await tester.pumpAndSettle();
    return (serveur, session);
  }

  testWidgets('« Mon compte » depuis le menu ⋮ : e-mail, nom, langue, lien '
      'public, « Supprimer mon compte » (D-239)', (tester) async {
    final (serveur, session) = await ouvrir(tester, const Locale('fr', 'FR'));
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Mon compte'));
    await tester.pumpAndSettle();
    expect(find.widgetWithText(AppBar, 'Mon compte'), findsOneWidget);

    // Adresse e-mail affichée, pas modifiable.
    final email = tester.widget<Text>(find.byKey(const Key('account-email')));
    expect(
      email.textSpan!.toPlainText(),
      'Adresse e-mail : marin@example.org (pas encore confirmée)',
    );

    // Nom : « Enregistrer » seulement après un changement.
    final enregistrer = find.byKey(const Key('account-name-save'));
    expect(tester.widget<FilledButton>(enregistrer).onPressed, isNull);
    await tester.enterText(find.byKey(const Key('account-name')), ' Marine ');
    await tester.pump();
    await tester.tap(enregistrer);
    await tester.pumpAndSettle();
    expect(serveur.corps['PATCH /v1/compte'], {'nom': 'Marine'});
    expect(serveur.nomNavigateur, 'Marine');
    expect(tester.widget<FilledButton>(enregistrer).onPressed, isNull);

    // Case du lien public.
    expect(serveur.lienPublic, isTrue);
    await tester.tap(find.byKey(const Key('account-public-link')));
    await tester.pumpAndSettle();
    expect(serveur.lienPublic, isFalse);

    // Même réglage « Langue » que dans « Paramètres ».
    await tester.tap(find.byKey(const Key('account-language')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('English (anglais)').last);
    await tester.pumpAndSettle();
    expect(session.langue, 'en');
    expect(find.widgetWithText(AppBar, 'My account'), findsOneWidget);
    expect(serveur.corps['PATCH /v1/compte'], {'langue': 'en'});

    // « Supprimer mon compte » ouvre l'écran de suppression.
    await tester.ensureVisible(find.byKey(const Key('account-delete')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-delete')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('delete-account-confirm')), findsOneWidget);
  });

  testWidgets('menu ⋮ en anglais : « My account » (D-239)', (tester) async {
    await ouvrir(tester, const Locale('en', 'US'));
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    expect(find.text('My account'), findsOneWidget);
    // « Supprimer mon compte » reste aussi dans « Assistance ».
    await tester.tap(find.text('Help'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('assistance-delete-account')), findsOneWidget);
  });
}
