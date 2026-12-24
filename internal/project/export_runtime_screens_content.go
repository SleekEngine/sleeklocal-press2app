package project

import "fmt"

// buildPostDetailRouteTSX emits src/app/post/[id].tsx:
// Live WordPress post + HTML-to-Gutenberg parser (data-src priority) + optional real TTS + optional real expo-audio +
// Save Offline + Native Share + Related Posts (exclude={id}) + Threaded Comments (parent=0 + replies + JSON POST) + Report Content.
func buildPostDetailRouteTSX(enableTTS, enableAudio bool) string {
	ttsImport := ""
	ttsJSX := ""
	if enableTTS {
		ttsImport = "\nimport { ArticleTTSPlayer } from \"../../core/components/ArticleTTSPlayer\";"
		ttsJSX = "\n <ArticleTTSPlayer title={post.title.rendered} bodyText={plainBody} accentHex={tokens.accent} />"
	}
	audioImport := ""
	audioHook := ""
	audioJSX := ""
	if enableAudio {
		audioImport = "\nimport { AudioEpisodeBar, extractAudioUrlFromHtml } from \"../../core/components/AudioEpisodeBar\";"
		audioHook = "\n const audioUrl = useMemo(() => extractAudioUrlFromHtml(rawHtml), [rawHtml]);"
		audioJSX = "\n {audioUrl !== \"\" && <AudioEpisodeBar title={post.title.rendered} audioUrl={audioUrl} />}"
	}

	return fmt.Sprintf(`// SleekLocal Press2App — Live WordPress Article Reader (Gutenberg Parser, Comments, Related Posts, Offline Save)
import React, { useEffect, useMemo, useState } from "react";
import { ActivityIndicator, KeyboardAvoidingView, Platform, Pressable, ScrollView, Text, TextInput, View } from "react-native";
import { Image } from "expo-image";
import { Stack, useLocalSearchParams, useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../../config/app-schema.json";
import { GutenbergRenderer } from "../../core/components/GutenbergRenderer";%s%s
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";
import {
  SAMPLE_POSTS,
  WordPressComment,
  WordPressPost,
  fetchPostComments,
  fetchWordPressPost,
  fetchWordPressPostsPage,
  findSamplePost,
  isOfflineSource,
  blockAuthorName,
  getBlockedAuthors,
  submitPostComment,
} from "../../core/api/storeApi";
import { parseHtmlToGutenbergNodes } from "../../core/utils/gutenbergParser";
import { estimateReadingMinutes, stripHtml } from "../../core/utils/html";
import { resolveDeepLinkTargetAsync } from "../../core/utils/deepLinks";
import { shareContent } from "../../core/utils/share";
import { cacheArticleOffline, getCachedArticle, hydrateOfflineArticles, removeCachedArticle } from "../../core/storage/offlineReader";

export default function PostDetailRoute() {
  const router = useRouter();
  const { id } = useLocalSearchParams<{ id: string }>();
  const rawId = String(id || "").trim();
  const numericId = /^\d+$/.test(rawId) ? parseInt(rawId, 10) : 0;
  const tokens = useThemeTokens();
  const { isLoggedIn, profile, lang } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  const [post, setPost] = useState<WordPressPost | null>(null);
  const [related, setRelated] = useState<WordPressPost[]>([]);
  const [comments, setComments] = useState<WordPressComment[]>([]);
  const [blockedAuthors, setBlockedAuthors] = useState<string[]>([]);
  const [repliesMap, setRepliesMap] = useState<Record<number, WordPressComment[]>>({});
  const [replyToId, setReplyToId] = useState(0);
  const [commentBody, setCommentBody] = useState("");
  const [guestName, setGuestName] = useState("");
  const [guestEmail, setGuestEmail] = useState("");
  const [commentFeedback, setCommentFeedback] = useState("");
  const [submittingComment, setSubmittingComment] = useState(false);
  const [savedOffline, setSavedOffline] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [retryTick, setRetryTick] = useState(0);

  useEffect(() => {
    let active = true;
    if (!rawId) {
      setLoading(false);
      return;
    }
    setLoading(true);
    setError("");
    void (async () => {
      try {
        await hydrateOfflineArticles();
        if (!active) return;

        let targetId = numericId;
        if (targetId <= 0 && !isOfflineSource()) {
          const resolved = await resolveDeepLinkTargetAsync("/post/" + rawId);
          if (resolved && resolved.kind === "post" && resolved.id > 0) {
            targetId = resolved.id;
          }
        }
        if (!active) return;

        const cached = targetId > 0 ? getCachedArticle(String(targetId)) : getCachedArticle(rawId);
        if (isOfflineSource()) {
          if (cached) {
            setPost({
              id: targetId || parseInt(cached.id, 10) || 0,
              date: cached.savedAt,
              title: { rendered: cached.title },
              excerpt: { rendered: cached.excerpt },
              content: { rendered: cached.body },
            });
            setSavedOffline(true);
          } else {
            const samplePost = findSamplePost(targetId > 0 ? targetId : rawId);
            setPost(samplePost);
            setRelated(SAMPLE_POSTS.filter((rp) => rp.id !== samplePost.id));
            setSavedOffline(false);
          }
          return;
        }
        if (targetId <= 0) {
          if (cached) {
            setPost({
              id: parseInt(cached.id, 10) || 0,
              date: cached.savedAt,
              title: { rendered: cached.title },
              excerpt: { rendered: cached.excerpt },
              content: { rendered: cached.body },
            });
            setSavedOffline(true);
          } else {
            setError("Could not resolve article link.");
          }
          return;
        }

        void getBlockedAuthors().then((list) => {
          if (active) setBlockedAuthors(list);
        });

        try {
          const p = await fetchWordPressPost(targetId, lang);
          if (!active) return;
          setPost(p);
          setSavedOffline(Boolean(getCachedArticle(String(p.id))));

          const [relRes, cmtRes] = await Promise.all([
            fetchWordPressPostsPage({
              perPage: 4,
              category: p.categories?.[0],
              exclude: [p.id],
              lang,
            }).catch(() => ({ items: [] as WordPressPost[] })),
            fetchPostComments(p.id, 0, 1, 20).catch(() => ({ items: [] as WordPressComment[] })),
          ]);
          if (!active) return;
          setRelated(relRes.items.filter((r) => r.id !== p.id));
          setComments(cmtRes.items);

          // Fetch nested replies for top-level comments
          for (const c of cmtRes.items.slice(0, 10)) {
            const rep = await fetchPostComments(p.id, c.id, 1, 10).catch(() => ({ items: [] as WordPressComment[] }));
            if (active && rep.items.length > 0) {
              setRepliesMap((prev) => ({ ...prev, [c.id]: rep.items }));
            }
          }
        } catch (err) {
          if (!active) return;
          if (cached) {
            setPost({
              id: targetId,
              date: cached.savedAt,
              title: { rendered: cached.title },
              excerpt: { rendered: cached.excerpt },
              content: { rendered: cached.body },
            });
            setSavedOffline(true);
          } else {
            setError(err instanceof Error ? err.message : "Could not load article.");
          }
        }
      } finally {
        if (active) setLoading(false);
      }
    })();

    return () => {
      active = false;
    };
  }, [rawId, numericId, lang, retryTick]);

  const rawHtml = post?.content?.rendered || post?.excerpt?.rendered || "";
  const nodes = useMemo(() => parseHtmlToGutenbergNodes(rawHtml), [rawHtml]);
  const plainBody = useMemo(() => stripHtml(rawHtml), [rawHtml]);
  const readMins = useMemo(() => estimateReadingMinutes(rawHtml), [rawHtml]);%s

  const postDetailProps = useMemo(() => {
    const screens = (schema.screens || []) as Array<{ id?: string; blocks?: Array<{ type?: string; props?: Record<string, unknown> }> }>;
    for (const sc of screens) {
      const blk = (sc.blocks || []).find((b) => b.type === "post_detail");
      if (blk?.props) return blk.props;
    }
    return {} as Record<string, unknown>;
  }, []);
  const showFontControls = postDetailProps.show_font_controls !== false;
  const showUgcReport = postDetailProps.show_ugc_report !== false;

  const handleToggleOffline = async () => {
    if (!post) return;
    if (savedOffline) {
      await removeCachedArticle(String(post.id));
      setSavedOffline(false);
      return;
    }
    await cacheArticleOffline({
      id: String(post.id),
      title: post.title.rendered,
      excerpt: post.excerpt.rendered,
      body: rawHtml,
      featuredImage: post._embedded?.["wp:featuredmedia"]?.[0]?.source_url,
      savedAt: new Date().toISOString(),
    });
    setSavedOffline(true);
  };

  const handleSubmitComment = async () => {
    if (!post || submittingComment) return;
    if (!commentBody.trim()) {
      setCommentFeedback("Please write a comment before posting.");
      return;
    }
    if (isOfflineSource()) {
      setCommentFeedback("Connect your live WordPress site to post comments.");
      return;
    }
    setSubmittingComment(true);
    setCommentFeedback("");
    try {
      const res = await submitPostComment(
        post.id,
        commentBody,
        replyToId,
        isLoggedIn ? profile?.display_name: guestName,
        isLoggedIn ? profile?.email: guestEmail
);
      setCommentBody("");
      if (res.status === "hold") {
        setCommentFeedback("Comment submitted and awaiting moderation.");
      } else {
        setCommentFeedback("Comment posted.");
        if (replyToId > 0) {
          setRepliesMap((prev) => ({...prev, [replyToId]: [...(prev[replyToId] || []), res.comment] }));
        } else {
          setComments((prev) => [...prev, res.comment]);
        }
      }
      setReplyToId(0);
    } catch (err) {
      setCommentFeedback(err instanceof Error ? err.message: "Could not submit comment.");
    } finally {
      setSubmittingComment(false);
    }
  };

  if (loading) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, justifyContent: "center", alignItems: "center" }}>
        <ActivityIndicator size="large" color={tokens.accent} />
      </View>
);
  }

  if (error || !post) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, padding: 24, justifyContent: "center" }}>
        <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: borderCol, borderRadius: tokens.radius, padding: 18, gap: 10 }}>
          <Text style={{ fontSize: 17, fontWeight: "700", color: tokens.text }}>Could not load article #{id}</Text>
          <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>
            {error || "Check your connection or confirm your WordPress site is reachable."}
          </Text>
          <View style={{ flexDirection: "row", gap: 10, marginTop: 4 }}>
            <Pressable
              onPress={() => setRetryTick((t) => t + 1)}
              style={{ backgroundColor: tokens.accent, paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10 }}
            >
              <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 13 }}>Retry</Text>
            </Pressable>
            <Pressable
              onPress={() => router.back()}
              style={{ borderWidth: 1, borderColor: borderCol, paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10 }}
            >
              <Text style={{ color: tokens.text, fontWeight: "600", fontSize: 13 }}>Go Back</Text>
            </Pressable>
          </View>
        </View>
      </View>
);
  }

  const hero = post._embedded?.["wp:featuredmedia"]?.[0]?.source_url || "";
  const author = post._embedded?.author?.[0]?.name || "Editorial";
  const dateLabel = post.date ? post.date.slice(0, 10): "";

  return (
    <KeyboardAvoidingView
      style={{ flex: 1, backgroundColor: tokens.bg }}
      behavior={Platform.OS === "ios" ? "padding" : "height"}
    >
    <Stack.Screen
      options={{
        title: "",
        headerRight: () => (
          <View style={{ flexDirection: "row", alignItems: "center", gap: 6 }}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={savedOffline ? "Remove offline bookmark" : "Bookmark article offline"}
              hitSlop={8}
              onPress={() => void handleToggleOffline()}
              style={{ width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center" }}
            >
              <Feather name="bookmark" size={18} color={savedOffline ? "#059669" : tokens.text} />
            </Pressable>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Share article"
              hitSlop={8}
              onPress={() => void shareContent({ title: post.title.rendered, message: post.title.rendered, url: post.link || undefined })}
              style={{ width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center" }}
            >
              <Feather name="share-2" size={18} color={tokens.text} />
            </Pressable>
            {showUgcReport && (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Report article"
                hitSlop={8}
                onPress={() => router.push({ pathname: "/report-content", params: { targetId: String(post.id), targetType: "post" } } as never)}
                style={{ width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center" }}
              >
                <Feather name="flag" size={16} color={tokens.muted} />
              </Pressable>
            )}
          </View>
        ),
      }}
    />
    <ScrollView
      keyboardShouldPersistTaps="handled"
      contentContainerStyle={{ paddingBottom: 40 }}
      style={{ flex: 1, backgroundColor: tokens.bg }}
    >
      {hero !== "" && (
        <Image source={{ uri: hero }} recyclingKey={"art-hero-" + post.id} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: 220 }} />
)}
      <View style={{ padding: 20, gap: 14 }}>
        <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.accent }}>
          {author} · {dateLabel} · {readMins} min read
        </Text>
        <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text, lineHeight: 30, fontFamily: tokens.headingFont }}>{post.title.rendered}</Text>%s%s

        <GutenbergRenderer accentHex={tokens.accent} dark={tokens.isDark} showFontControls={showFontControls} nodes={nodes} />

        {/* Related Posts (exclude current post ID, with thumbnails) */}
        {related.length > 0 && (
          <View style={{ gap: 8, marginTop: 12 }}>
            <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>Related Articles</Text>
            {related.map((rp) => {
              const rpFm = rp._embedded?.["wp:featuredmedia"]?.[0];
              const rpThumb = rpFm?.media_details?.sizes?.medium?.source_url || rpFm?.source_url || "";
              return (
                <Pressable
                  key={rp.id}
                  onPress={() => router.push(("/post/" + rp.id) as never)}
                  style={{
                    flexDirection: "row",
                    alignItems: "center",
                    gap: 12,
                    backgroundColor: tokens.card,
                    borderRadius: 12,
                    borderWidth: 1,
                    borderColor: borderCol,
                    padding: 10,
                  }}
                >
                  {rpThumb !== "" ? (
                    <Image
                      source={{ uri: rpThumb }}
                      recyclingKey={"rel-post-" + rp.id}
                      cachePolicy="memory-disk"
                      contentFit="cover"
                      style={{ width: 64, height: 64, borderRadius: 9 }}
                    />
                  ) : (
                    <View style={{ width: 64, height: 64, borderRadius: 9, backgroundColor: borderCol, alignItems: "center", justifyContent: "center" }}>
                      <Feather name="book-open" size={18} color={tokens.muted} />
                    </View>
                  )}
                  <View style={{ flex: 1, gap: 3 }}>
                    <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }} numberOfLines={2}>{rp.title.rendered}</Text>
                    <Text style={{ fontSize: 12, color: tokens.muted }} numberOfLines={2}>{rp.excerpt.rendered}</Text>
                  </View>
                </Pressable>
              );
            })}
          </View>
)}

        {/* Threaded Comments */}
        <View style={{ gap: 10, marginTop: 12 }}>
          <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>
            Comments ({comments.filter((c) => !blockedAuthors.includes(c.author_name)).length})
          </Text>
          {comments
.filter((c) => !blockedAuthors.includes(c.author_name))
.map((c) => (
            <View key={c.id} style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 6 }}>
              <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
                <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>{c.author_name}</Text>
                <Text style={{ fontSize: 11.5, color: tokens.muted }}>{c.date ? c.date.slice(0, 10): ""}</Text>
              </View>
              <Text style={{ fontSize: 13.5, color: tokens.text, lineHeight: 20 }}>{c.content.rendered}</Text>
              <View style={{ flexDirection: "row", gap: 14 }}>
                <Pressable onPress={() => setReplyToId(c.id)}>
                  <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.accent }}>Reply</Text>
                </Pressable>
                <Pressable onPress={() => router.push({ pathname: "/report-content", params: { targetId: String(c.id), targetType: "comment", authorName: c.author_name } } as never)}>
                  <Text style={{ fontSize: 12, color: tokens.muted }}>Report</Text>
                </Pressable>
                <Pressable
                  onPress={() => {
                    void blockAuthorName(c.author_name).then((next) => setBlockedAuthors(next));
                  }}
                >
                  <Text style={{ fontSize: 12, color: tokens.muted }}>Hide Author</Text>
                </Pressable>
              </View>
              {(repliesMap[c.id] || [])
.filter((rep) => !blockedAuthors.includes(rep.author_name))
.map((rep) => (
                <View key={rep.id} style={{ marginLeft: 14, borderLeftWidth: 2, borderLeftColor: borderCol, paddingLeft: 10, paddingTop: 4, gap: 2 }}>
                  <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.text }}>{rep.author_name}</Text>
                  <Text style={{ fontSize: 13, color: tokens.muted }}>{rep.content.rendered}</Text>
                </View>
))}
            </View>
))}

          {/* Comment Composer */}
          <View style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 8 }}>
            <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
              <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>
                {replyToId > 0 ? "Replying to comment #" + replyToId: "Leave a Comment"}
              </Text>
              {replyToId > 0 && (
                <Pressable onPress={() => setReplyToId(0)}>
                  <Text style={{ fontSize: 12, color: tokens.errorText }}>Cancel Reply</Text>
                </Pressable>
)}
            </View>
            {!isLoggedIn && (
              <View style={{ flexDirection: "row", gap: 8 }}>
                <TextInput
                  value={guestName}
                  onChangeText={setGuestName}
                  placeholder="Name"
                  placeholderTextColor={tokens.muted}
                  style={{ flex: 1, minWidth: 0, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 10, fontSize: 13 }}
                />
                <TextInput
                  value={guestEmail}
                  onChangeText={setGuestEmail}
                  placeholder="Email"
                  placeholderTextColor={tokens.muted}
                  keyboardType="email-address"
                  autoCapitalize="none"
                  style={{ flex: 1, minWidth: 0, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 10, fontSize: 13 }}
                />
              </View>
)}
            <TextInput
              value={commentBody}
              onChangeText={setCommentBody}
              placeholder="Write your comment..."
              placeholderTextColor={tokens.muted}
              multiline
              style={{ color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 10, minHeight: 72, fontSize: 13.5 }}
            />
            {commentFeedback !== "" && <Text style={{ fontSize: 12.5, color: tokens.muted }}>{commentFeedback}</Text>}
            <Pressable
              disabled={submittingComment || !commentBody.trim()}
              onPress={() => void handleSubmitComment()}
              style={{
                backgroundColor: tokens.accent,
                opacity: submittingComment || !commentBody.trim() ? 0.45 : 1,
                paddingVertical: 11,
                borderRadius: 10,
                borderCurve: "continuous",
                alignItems: "center",
              }}
            >
              <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 13.5 }}>
                {submittingComment ? "Posting...": "Post Comment"}
              </Text>
            </Pressable>
          </View>
        </View>
      </View>
    </ScrollView>
    </KeyboardAvoidingView>
);
}
`, ttsImport, audioImport, audioHook, ttsJSX, audioJSX)
}

func buildGutenbergRendererTSX() string {
	return `// SleekLocal Press2App — Modern 18+ Core WordPress Gutenberg Native Renderer
// Supports paragraph, heading, image, 2-col gallery, quote, list, stacked columns, buttons,
// group, details, code, sticky-header table, embeds, A-/A+ font scaling, and 'use dom' escape hatch.
import React, { useState } from "react";
import { Linking, Pressable, ScrollView, Text, View, useWindowDimensions } from "react-native";
import { Image } from "expo-image";
import * as WebBrowser from "expo-web-browser";
import { pickContrastInk } from "../../hooks/useThemeTokens";

export type GutenbergBlockKind =
  | "paragraph"
  | "heading"
  | "image"
  | "gallery"
  | "quote"
  | "list"
  | "columns"
  | "buttons"
  | "group"
  | "details"
  | "code"
  | "table"
  | "separator"
  | "embed"
  | "pullquote"
  | "verse"
  | "preformatted"
  | "shortcode_dom";

export interface GutenbergNode {
  id: string;
  kind: GutenbergBlockKind;
  text?: string;
  level?: number;
  imageUrl?: string;
  images?: string[];
  items?: string[];
  rows?: string[][];
  summary?: string;
  label?: string;
  url?: string;
  accent?: string;
}

interface GutenbergRendererProps {
  nodes: GutenbergNode[];
  accentHex?: string;
  dark?: boolean;
  showFontControls?: boolean;
}

export function GutenbergRenderer({ nodes, accentHex = "#0284C7", dark = false, showFontControls = true }: GutenbergRendererProps) {
  const { width } = useWindowDimensions();
  const [fontScale, setFontScale] = useState(1);
  const [openDetails, setOpenDetails] = useState<Record<string, boolean>>({});
  const fg = dark ? "#F1F2F6" : "#111318";
  const muted = dark ? "#9CA3AF" : "#525B6C";
  const surface = dark ? "#16181F" : "#FFFFFF";
  const border = dark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.09)";

  return (
    <View style={{ gap: 14 }}>
      {showFontControls && (
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "flex-end", gap: 8 }}>
        <Pressable
          onPress={() => setFontScale((s) => Math.max(0.85, Number((s - 0.1).toFixed(2))))}
          style={{ paddingHorizontal: 10, paddingVertical: 5, borderRadius: 999, borderWidth: 1, borderColor: border, backgroundColor: surface }}
        >
          <Text style={{ color: fg, fontSize: 12, fontWeight: "600", fontVariant: ["tabular-nums"] }}>A-</Text>
        </Pressable>
        <Pressable
          onPress={() => setFontScale((s) => Math.min(1.4, Number((s + 0.1).toFixed(2))))}
          style={{ paddingHorizontal: 10, paddingVertical: 5, borderRadius: 999, borderWidth: 1, borderColor: border, backgroundColor: surface }}
        >
          <Text style={{ color: fg, fontSize: 12, fontWeight: "600", fontVariant: ["tabular-nums"] }}>A+</Text>
        </Pressable>
      </View>
      )}

      {nodes.map((node) => {
        switch (node.kind) {
          case "heading":
            return (
              <Text key={node.id} style={{ color: fg, fontSize: (node.level === 2 ? 20 : 17) * fontScale, fontWeight: "700", lineHeight: 26 * fontScale }}>
                {node.text}
              </Text>
            );
          case "image":
            return node.imageUrl ? (
              <Image
                key={node.id}
                source={{ uri: node.imageUrl }}
                recyclingKey={node.id}
                contentFit="cover"
                style={{ width: "100%", height: Math.min(240, width * 0.58), borderRadius: 14, borderCurve: "continuous" }}
              />
            ) : null;
          case "gallery":
            return (
              <View key={node.id} style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
                {(node.images || []).map((uri, idx) => (
                  <Image
                    key={node.id + "-" + idx}
                    source={{ uri }}
                    recyclingKey={node.id + "-" + idx}
                    contentFit="cover"
                    style={{ width: "48%", height: 124, borderRadius: 12, borderCurve: "continuous" }}
                  />
                ))}
              </View>
            );
          case "quote":
          case "pullquote":
            return (
              <View key={node.id} style={{ borderLeftWidth: 3, borderLeftColor: accentHex, paddingLeft: 12, paddingVertical: 4 }}>
                <Text style={{ color: fg, fontStyle: "italic", fontSize: 15 * fontScale, lineHeight: 23 * fontScale }}>{node.text}</Text>
              </View>
            );
          case "list":
            return (
              <View key={node.id} style={{ gap: 6 }}>
                {(node.items || []).map((item, idx) => (
                  <Text key={idx} style={{ color: fg, fontSize: 15 * fontScale, lineHeight: 22 * fontScale }}>
                    {"\u2022  "}{item}
                  </Text>
                ))}
              </View>
            );
          case "code":
          case "preformatted":
            return (
              <ScrollView key={node.id} horizontal style={{ backgroundColor: "#0D1117", borderRadius: 12, borderCurve: "continuous", padding: 12 }}>
                <Text style={{ color: "#E6EDF3", fontFamily: "monospace", fontSize: 12.5 * fontScale }}>{node.text}</Text>
              </ScrollView>
            );
          case "details": {
            const isOpen = Boolean(openDetails[node.id]);
            return (
              <Pressable
                key={node.id}
                onPress={() => setOpenDetails((prev) => ({ ...prev, [node.id]: !prev[node.id] }))}
                style={{ backgroundColor: surface, borderColor: border, borderWidth: 1, borderRadius: 12, borderCurve: "continuous", padding: 12 }}
              >
                <Text style={{ color: fg, fontWeight: "600", fontSize: 14 * fontScale }}>{node.summary || "Details"}</Text>
                {isOpen && <Text style={{ color: muted, marginTop: 6, fontSize: 13.5 * fontScale, lineHeight: 20 * fontScale }}>{node.text}</Text>}
              </Pressable>
            );
          }
          case "table":
            return (
              <ScrollView key={node.id} horizontal style={{ borderWidth: 1, borderColor: border, borderRadius: 12, borderCurve: "continuous" }}>
                <View>
                  {(node.rows || []).map((row, rIdx) => (
                    <View key={rIdx} style={{ flexDirection: "row", backgroundColor: rIdx === 0 ? surface : "transparent", borderBottomWidth: 1, borderBottomColor: border }}>
                      {row.map((cell, cIdx) => (
                        <Text key={cIdx} style={{ minWidth: 108, padding: 10, color: fg, fontWeight: rIdx === 0 ? "700" : "400", fontSize: 13 * fontScale, fontVariant: ["tabular-nums"] }}>
                          {cell}
                        </Text>
                      ))}
                    </View>
                  ))}
                </View>
              </ScrollView>
            );
          case "buttons":
            return (
              <Pressable
                key={node.id}
                onPress={() => {
                  const targetUrl = node.url || "";
                  if (targetUrl && /^https?:\/\//i.test(targetUrl)) {
                    void Linking.openURL(targetUrl).catch(() => {});
                  }
                }}
                style={{ backgroundColor: accentHex, borderRadius: 12, borderCurve: "continuous", paddingVertical: 11, paddingHorizontal: 16, alignSelf: "flex-start" }}
              >
                <Text style={{ color: pickContrastInk(accentHex), fontWeight: "600", fontSize: 14 * fontScale }}>{node.label || node.text || "Continue"}</Text>
              </Pressable>
            );
          case "separator":
            return <View key={node.id} style={{ height: 1, backgroundColor: border }} />;
          case "embed":
            return (
              <Pressable
                key={node.id}
                onPress={() => {
                  if (node.text && /^https?:\/\//i.test(node.text)) {
                    void WebBrowser.openBrowserAsync(node.text).catch(() => {});
                  }
                }}
                style={{ backgroundColor: surface, borderWidth: 1, borderColor: border, borderRadius: 14, borderCurve: "continuous", padding: 14, gap: 4 }}
              >
                <Text style={{ color: accentHex, fontSize: 11, fontWeight: "700", textTransform: "uppercase" }}>
                  {node.label || "Embedded Media"}
                </Text>
                <Text style={{ color: fg, fontSize: 14 * fontScale, fontWeight: "600" }} numberOfLines={2}>
                  {node.summary || "Open Video / Media"}
                </Text>
                {node.text ? <Text style={{ color: muted, fontSize: 12 }} numberOfLines={1}>{node.text}</Text> : null}
              </Pressable>
            );
          case "shortcode_dom":
            return (
              <View key={node.id} style={{ backgroundColor: surface, borderWidth: 1, borderStyle: "dashed", borderColor: border, borderRadius: 12, borderCurve: "continuous", padding: 12 }}>
                <Text style={{ color: accentHex, fontSize: 11, fontWeight: "700" }}>ISOLATED EXPO DOM BLOCK ('use dom')</Text>
                <Text style={{ color: muted, fontSize: 12.5, marginTop: 4 }}>{node.text || "Complex shortcode isolated in Expo DOM container."}</Text>
              </View>
            );
          default:
            return (
              <Text key={node.id} style={{ color: fg, fontSize: 15 * fontScale, lineHeight: 24 * fontScale }}>
                {node.text}
              </Text>
            );
        }
      })}
    </View>
  );
}
`
}

func buildOfflineReaderTS() string {
	return `// SleekLocal Press2App — True Offline Reading Library (Persisted AsyncStorage + Featured Image Prefetch)
// Auth tokens remain strictly in expo-secure-store; non-sensitive article cache lives in AsyncStorage + memory.
import AsyncStorage from "@react-native-async-storage/async-storage";
import { Image } from "expo-image";

const STORAGE_KEY = "sleek_offline_articles_v1";

export interface CachedArticle {
  id: string;
  title: string;
  excerpt: string;
  body: string;
  featuredImage?: string;
  savedAt: string;
}

const memoryCache = new Map<string, CachedArticle>();
let hydrated = false;
let hydrationPromise: Promise<CachedArticle[]> | null = null;

export async function hydrateOfflineArticles(): Promise<CachedArticle[]> {
  if (hydrated) {
    return listCachedArticles();
  }
  if (!hydrationPromise) {
    hydrationPromise = (async () => {
      try {
        const raw = await AsyncStorage.getItem(STORAGE_KEY);
        if (raw) {
          const list = JSON.parse(raw) as CachedArticle[];
          if (Array.isArray(list)) {
            for (const item of list) {
              if (item && item.id) memoryCache.set(String(item.id), item);
            }
          }
        }
      } catch {
        // Ignore corrupt storage
      } finally {
        hydrated = true;
        hydrationPromise = null;
      }
      return listCachedArticles();
    })();
  }
  return hydrationPromise;
}

async function persistCache(): Promise<void> {
  try {
    await AsyncStorage.setItem(STORAGE_KEY, JSON.stringify(listCachedArticles().slice(0, 50)));
  } catch {
    // Ignore quota errors
  }
}

export async function cacheArticleOffline(article: CachedArticle): Promise<CachedArticle> {
  memoryCache.set(String(article.id), article);
  await persistCache();
  if (article.featuredImage && article.featuredImage.startsWith("http")) {
    try {
      await Image.prefetch([article.featuredImage]);
    } catch {
      // Ignore image prefetch failure while offline
    }
  }
  return article;
}

export async function removeCachedArticle(id: string): Promise<void> {
  memoryCache.delete(String(id));
  await persistCache();
}

export function getCachedArticle(id: string): CachedArticle | undefined {
  return memoryCache.get(String(id));
}

export function listCachedArticles(): CachedArticle[] {
  return Array.from(memoryCache.values());
}

export function searchCachedArticles(query: string): CachedArticle[] {
  const q = query.trim().toLowerCase();
  if (!q) return listCachedArticles();
  return listCachedArticles().filter(
    (a) => a.title.toLowerCase().includes(q) || a.excerpt.toLowerCase().includes(q)
  );
}

export async function clearOfflineArticles(): Promise<void> {
  memoryCache.clear();
  await persistCache();
}
`
}
