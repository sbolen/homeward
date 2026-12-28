/* Homeward website — progressive enhancements only. */
(function () {
  "use strict";

  var doc = document;

  function ready(fn) {
    if (doc.readyState === "loading") {
      doc.addEventListener("DOMContentLoaded", fn, { once: true });
    } else {
      fn();
    }
  }

  ready(function () {
    /* Sticky header shadow */
    var header = doc.querySelector(".site-header");
    if (header) {
      var onScroll = function () {
        header.classList.toggle("is-scrolled", window.scrollY > 8);
      };
      onScroll();
      window.addEventListener("scroll", onScroll, { passive: true });
    }

    /* Mobile navigation */
    var toggle = doc.querySelector(".nav__toggle");
    var links = doc.querySelector(".nav__links");
    if (toggle && links) {
      var setOpen = function (open) {
        toggle.setAttribute("aria-expanded", String(open));
        links.classList.toggle("is-open", open);
        toggle.setAttribute("aria-label", open ? "Close navigation" : "Open navigation");
      };
      toggle.addEventListener("click", function () {
        setOpen(toggle.getAttribute("aria-expanded") !== "true");
      });
      links.addEventListener("click", function (event) {
        if (event.target.closest("a")) setOpen(false);
      });
      doc.addEventListener("keydown", function (event) {
        if (event.key === "Escape" && toggle.getAttribute("aria-expanded") === "true") {
          setOpen(false);
          toggle.focus();
        }
      });
      doc.addEventListener("click", function (event) {
        if (
          toggle.getAttribute("aria-expanded") === "true" &&
          !links.contains(event.target) &&
          !toggle.contains(event.target)
        ) {
          setOpen(false);
        }
      });
    }

    /* Copy buttons for code blocks and install snippets */
    var copyButtons = doc.querySelectorAll(".copy-btn");
    copyButtons.forEach(function (button) {
      button.addEventListener("click", function () {
        var container = button.closest(".code-block, .install-snippet");
        var code = container ? container.querySelector("pre") : null;
        if (!code) return;
        var text = code.innerText.replace(/\n$/, "");
        var original = button.getAttribute("data-label") || button.textContent.trim();
        button.setAttribute("data-label", original);

        var done = function (ok) {
          button.textContent = ok ? "Copied" : "Press Ctrl+C";
          button.classList.toggle("is-copied", ok);
          window.setTimeout(function () {
            button.textContent = original;
            button.classList.remove("is-copied");
          }, 1800);
        };

        if (navigator.clipboard && window.isSecureContext) {
          navigator.clipboard.writeText(text).then(
            function () { done(true); },
            function () { fallbackCopy(text, done); }
          );
        } else {
          fallbackCopy(text, done);
        }
      });
    });

    function fallbackCopy(text, done) {
      var area = doc.createElement("textarea");
      area.value = text;
      area.setAttribute("readonly", "");
      area.style.position = "fixed";
      area.style.opacity = "0";
      doc.body.appendChild(area);
      area.select();
      var ok = false;
      try {
        ok = doc.execCommand("copy");
      } catch (err) {
        ok = false;
      }
      doc.body.removeChild(area);
      done(ok);
    }

    /* Docs table of contents highlight */
    var tocLinks = Array.prototype.slice.call(doc.querySelectorAll(".docs-toc a[href^='#']"));
    if (tocLinks.length && "IntersectionObserver" in window) {
      var byId = {};
      var targets = [];
      tocLinks.forEach(function (link) {
        var id = link.getAttribute("href").slice(1);
        var el = doc.getElementById(id);
        if (el) {
          byId[id] = link;
          targets.push(el);
        }
      });
      var setActive = function (id) {
        tocLinks.forEach(function (link) {
          link.classList.toggle("is-active", link === byId[id]);
          if (link === byId[id]) {
            link.setAttribute("aria-current", "true");
          } else {
            link.removeAttribute("aria-current");
          }
        });
      };
      if (targets.length) {
        var visible = new Map();
        var observer = new IntersectionObserver(
          function (entries) {
            entries.forEach(function (entry) {
              if (entry.isIntersecting) {
                visible.set(entry.target.id, entry.boundingClientRect.top);
              } else {
                visible.delete(entry.target.id);
              }
            });
            if (visible.size) {
              var topId = Array.from(visible.entries()).sort(function (a, b) {
                return Math.abs(a[1]) - Math.abs(b[1]);
              })[0][0];
              setActive(topId);
            }
          },
          { rootMargin: "-110px 0px -62% 0px", threshold: 0 }
        );
        targets.forEach(function (el) { observer.observe(el); });
      }
    }

    /* Feature filters */
    var filterButtons = Array.prototype.slice.call(doc.querySelectorAll("[data-filter]"));
    var featureItems = Array.prototype.slice.call(doc.querySelectorAll(".feature-item"));
    var featureGroups = Array.prototype.slice.call(doc.querySelectorAll(".feature-group"));
    if (filterButtons.length && featureItems.length) {
      var empty = doc.querySelector(".feature-empty");
      var applyFilter = function (filter) {
        filterButtons.forEach(function (btn) {
          btn.setAttribute("aria-pressed", String(btn.getAttribute("data-filter") === filter));
        });
        var shown = 0;
        featureItems.forEach(function (item) {
          var show = filter === "all" || item.getAttribute("data-status") === filter;
          item.hidden = !show;
          if (show) shown += 1;
        });
        featureGroups.forEach(function (group) {
          var any = group.querySelector(".feature-item:not([hidden])");
          group.hidden = !any;
        });
        if (empty) empty.classList.toggle("is-visible", shown === 0);
      };
      filterButtons.forEach(function (btn) {
        btn.addEventListener("click", function () {
          applyFilter(btn.getAttribute("data-filter"));
        });
      });
    }

    /* FAQ search */
    var search = doc.querySelector("#faq-search");
    if (search) {
      var faqGroups = Array.prototype.slice.call(doc.querySelectorAll(".faq-group"));
      var faqItems = Array.prototype.slice.call(doc.querySelectorAll(".faq-main details.qa"));
      var noResults = doc.querySelector(".faq-no-results");
      var countEl = doc.querySelector(".faq-main__count");

      faqItems.forEach(function (item) {
        var summary = item.querySelector("summary");
        if (summary) summary.setAttribute("data-title", summary.textContent.trim());
      });

      var applySearch = function () {
        var query = search.value.trim().toLowerCase();
        var terms = query.split(/\s+/).filter(Boolean);
        var shown = 0;
        faqItems.forEach(function (item) {
          var haystack = (item.textContent || "").toLowerCase();
          var match = terms.every(function (term) { return haystack.indexOf(term) !== -1; });
          item.hidden = !match;
          if (match) {
            shown += 1;
            if (terms.length) item.open = true;
          }
        });
        faqGroups.forEach(function (group) {
          var groupItems = Array.prototype.slice.call(group.querySelectorAll("details.qa"));
          var any = groupItems.some(function (item) { return !item.hidden; });
          group.hidden = !any;
        });
        if (countEl) {
          countEl.textContent = terms.length
            ? shown + (shown === 1 ? " answer matches “" : " answers match “") + search.value.trim() + "”"
            : faqItems.length + " answers, grouped by what people ask first.";
        }
        if (noResults) noResults.classList.toggle("is-visible", shown === 0);
      };

      search.addEventListener("input", applySearch);
      var groupsLinks = doc.querySelectorAll(".faq-side a[href^='#']");
      groupsLinks.forEach(function (link) {
        link.addEventListener("click", function () {
          if (search.value.trim()) {
            search.value = "";
            applySearch();
          }
        });
      });
    }
  });
})();
