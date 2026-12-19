import React from 'react';
import { Code2, FolderOpen } from 'lucide-react';
import { desktopAPI } from '../../api/bridge';

export interface PublishIOSCodeTabProps {
  exportedDir: string;
  notify: (msg: string) => void;
}

export const PublishIOSCodeTab: React.FC<PublishIOSCodeTabProps> = ({ exportedDir, notify }) => {
  return (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
              <div className="glass-panel" style={{ padding: 18, display: 'flex', flexDirection: 'column', gap: 11 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span style={{ fontWeight: 600, fontSize: 14 }}>Full React Native Source Code (Expo SDK 58)</span>
                  <span className="badge">AGENTS.md + 4 Skills</span>
                </div>
                <p style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>
                  Emits clean <code>src/app/</code> Expo Router routes with React Native StyleSheet + typed theme tokens,{' '}
                  <code>GutenbergRenderer</code>, <code>OfflineReader</code>, App Store compliance screens, hash-protected re-export, and{' '}
                  <code>AGENTS.md</code> + <code>.agents/skills/</code>.
                </p>
                {exportedDir && (
                  <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                    <button
                      className="btn btn-sm"
                      onClick={() =>
                        void desktopAPI
.openFolder(exportedDir)
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open export folder'))
                      }
                    >
                      <FolderOpen size={13} />
                      <span>Open Export Folder</span>
                    </button>
                    <button
                      className="btn btn-sm"
                      onClick={() =>
                        void desktopAPI
.openInVSCode(exportedDir)
.then(() => notify('Opened exported project in VS Code.'))
.catch((err) => notify(err instanceof Error ? err.message: 'VS Code not found'))
                      }
                    >
                      <Code2 size={13} />
                      <span>Open in VS Code</span>
                    </button>
                  </div>
)}
              </div>
              <div className="glass-panel" style={{ padding: 18, display: 'flex', flexDirection: 'column', gap: 11 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                  <span style={{ fontWeight: 600, fontSize: 14 }}>iOS &amp; TestFlight Build Guide (From Windows)</span>
                  <span className="badge badge-accent">No Mac Required for Cloud Builds</span>
                </div>
                <p style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
                  Apple requires macOS / Xcode to compile native iOS binaries, but you can preview, build, and publish to TestFlight &amp; the App Store directly from Windows:
                </p>
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 10 }}>
                  <div className="bento-subtile" style={{ padding: 12, gap: 6 }}>
                    <div style={{ fontWeight: 600, fontSize: 12.5 }}>1. Instant iPhone Preview</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                      Click <strong>Phone QR</strong> in <strong>2. Design</strong> and scan with Expo Go on your iPhone over Wi-Fi for live Hot-Sync testing.
                    </div>
                  </div>
                  <div className="bento-subtile" style={{ padding: 12, gap: 6 }}>
                    <div style={{ fontWeight: 600, fontSize: 12.5 }}>2. Cloud iOS &amp; TestFlight (EAS)</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                      Export your project above, then run <code>npx eas-cli build --platform ios</code> and <code>npx eas-cli submit --platform ios</code> from Windows.
                    </div>
                  </div>
                  <div className="bento-subtile" style={{ padding: 12, gap: 6 }}>
                    <div style={{ fontWeight: 600, fontSize: 12.5 }}>3. Local Xcode Build (macOS)</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                      Copy the exported folder to any Mac with Xcode installed and run <code>npx expo prebuild --platform ios</code> followed by <code>npx expo run:ios</code>.
                    </div>
                  </div>
                </div>
              </div>
            </div>
  );
};
