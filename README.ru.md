<div align="center">

# oviron/mihomo

**Временный набор патчей поверх [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) для актуальных TLS-отпечатков и совместимости с Xray-core 26.12.22.**

[English](README.md) · **Русский**

<p>
  <a href="https://github.com/oviron/mihomo/releases/latest"><img src="https://img.shields.io/github/v/release/oviron/mihomo?style=flat-square&color=FF6B00&logo=github" alt="Последний релиз"></a>
  <a href="https://github.com/oviron/mihomo/actions/workflows/flint-test.yml"><img src="https://img.shields.io/github/actions/workflow/status/oviron/mihomo/flint-test.yml?branch=compat&style=flat-square&logo=githubactions&logoColor=white&label=compat%20tests" alt="Тесты"></a>
  <a href="https://github.com/MetaCubeX/mihomo/releases/tag/v1.19.35"><img src="https://img.shields.io/badge/upstream%20base-MetaCubeX%2Fmihomo%20v1.19.35-162B3D?style=flat-square" alt="База апстрима"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/oviron/mihomo?style=flat-square&color=2B6CB0" alt="Лицензия GPL-3.0"></a>
</p>

<p>
  <a href="#одна-ветка-одна-линия-выпусков">Выпуски</a> ·
  <a href="#чего-сейчас-не-хватает-в-апстриме">Матрица патчей</a> ·
  <a href="#политика-возврата-к-апстриму">Политика возврата</a> ·
  <a href="#экосистема-flint">Экосистема Flint</a>
</p>

</div>

> [!IMPORTANT]
> **Это временный форк-мост, а не постоянная замена апстрима.**
> Он существует только пока [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) отстаёт по конкретным актуальным фичам для работы с серверами `Xray-core 26.12.22` и свежими TLS-отпечатками браузеров. Он ребейзится на новые теги апстрима, а отдельные патчи **удаляются сразу, как только аналоги принимаются в апстрим**.

---

## Одна ветка, одна линия выпусков

Ветка `compat` — это тег апстрима плюс все правки ниже: отпечатки [oviron/utls](https://github.com/oviron/utls/blob/oviron/README.ru.md) (Firefox 158, Chrome 155) и исправления совместимости клиента с сервером `Xray-core 26.12.22`. Каждая описана в [FORK.md](FORK.md).

Теги — `v<апстрим>-flint.<n>`: версия апстрима, затем номер нашей сборки на ней. Это ядро [oviron/flint](https://github.com/oviron/flint/blob/main/README.ru.md) и, через [oviron/libmihomo-android](https://github.com/oviron/libmihomo-android/blob/main/README.ru.md), [oviron/flint-android](https://github.com/oviron/flint-android/blob/main/README.ru.md).

## Чего сейчас не хватает в апстриме

| Область | Апстрим `v1.19.36` | Этот набор патчей |
| :--- | :--- | :--- |
| **TLS-отпечатки браузеров** | `firefox` = Firefox 148; нет Chrome 155 | `firefox` = Firefox 158 (с 240-байтным GREASE ECH и X25519MLKEM768); добавлен `chrome155` |
| **P-256 key share и zstd CVE** | Теряет приватный ключ P-256; `klauspost/compress v1.17.9` | Сохраняет все классические key share; обновлён `klauspost/compress` до `v1.20.4` (`GHSA-fpmh-frq8-7rj8`) |
| **Паддинг XTLS Vision** | Не паддит внутренний ClientHello ≥ 900 Б (выдаёт размер PQ ClientHello) | Поддерживает закон паддинга `testseed` из Xray и ждёт целые TLS-записи перед direct copy |
| **Совместимость XHTTP / HTTPUpgrade / gRPC / REALITY** | Мелкие расхождения опций и заголовков с Xray-core 26.12.22 | Дефолты XHTTP, `?ed=N`, `client-version`, `grpc-opts.authority` |
| **Мёртвые узлы в группах** | При редком трафике группа стоит на мёртвом узле до плановой проверки | Два таймаута подряд запускают проверку узлов |
| **SOCKS5 / VLESS enc / XUDP** | Игнорирует код отказа SOCKS5; лимит 17000 Б; XUDP ID на процесс | Проверка кода ответа SOCKS5, лимит 16640 Б, переменная `MIHOMO_XUDP_BASEKEY` |

Исправления совместимости на каждый пуш проверяются интеграционными тестами `xraytest/` против реального `ghcr.io/xtls/xray-core:26.12.22`.

## Политика возврата к апстриму

- **Без долгосрочного расхождения:** структура модулей и формат конфига остаются совместимыми с апстримом `MetaCubeX/mihomo`.
- **Сброс патчей при ребейзе:** на каждый новый тег апстрима ветка перебазируется на него, а патчи, уже попавшие в апстрим, удаляются.
- **Теги релизов:** `v<апстрим>-flint.<n>` (например `v1.19.36-flint.1`), бинарники `linux-arm64` и `darwin-arm64` с `SHA256SUMS`.
- **Общая документация mihomo:** см. [wiki.metacubex.one](https://wiki.metacubex.one/) и [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo).

## Экосистема Flint

```mermaid
flowchart LR
  FD["<b>oviron/flint</b><br/>macOS · Windows · Linux"] --> MH
  FA["<b>oviron/flint-android</b><br/>Android-клиент"] --> LM["<b>oviron/libmihomo-android</b><br/>Android JNI .aar"]
  LM --> MH["<b>oviron/mihomo</b><br/>временные патчи"]
  MH --> UT["<b>oviron/utls</b><br/>временные патчи"]
  MH -. "ребейз на теги" .-> UP["MetaCubeX/mihomo"]
```

| Репозиторий | Роль | Статус |
| :--- | :--- | :--- |
| **[oviron/flint](https://github.com/oviron/flint/blob/main/README.ru.md)** | Нативный десктопный клиент (macOS AppKit, Windows WPF, Linux GTK 4) | Самостоятельный продукт |
| **[oviron/flint-android](https://github.com/oviron/flint-android/blob/main/README.ru.md)** | Android-клиент (Flutter + Kotlin Material 3) | Самостоятельный продукт |
| **[oviron/libmihomo-android](https://github.com/oviron/libmihomo-android/blob/main/README.ru.md)** | Отдельная Android JNI-библиотека `.aar` поверх mihomo | Самостоятельная библиотека |
| **[oviron/mihomo](https://github.com/oviron/mihomo/blob/compat/README.ru.md)** | Патчи поверх `MetaCubeX/mihomo` | Временный форк до апстрима |
| **[oviron/utls](https://github.com/oviron/utls/blob/oviron/README.ru.md)** | Firefox 158, Chrome 155, фикс P-256 key share и zstd CVE | Временный форк до апстрима |

## Лицензия

GNU General Public License v3.0 (GPL-3.0), без изменений относительно [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo). См. [LICENSE](LICENSE).
