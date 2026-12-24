## Added

- The Response Watermark card in Settings now has a "Strip provider footers" toggle (`watermarkStripProviders`, default follows the watermark switch): when on, a recognised upstream provider footer at the end of the answer is removed before the 9RouterX footer is added (allowlist, suffix-only; streamed answers strip a footer only when it arrives as one whole delta — fail-open). Changelog documents the feature, its default and the streaming limitation; id/zh translations added for the new labels.
