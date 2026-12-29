package siteexport

import "fmt"

// buildPage: afked.ai/build/ shows a build someone shared from AFKed, read
// only (founder, 2026-12-12: "copy and paste links"). Build Lab is archived
// (founder, 2026-12-29): the page names no Build Lab and gives no
// instruction to use it; existing links still show their build, with one
// link back to afked.ai. The build lives in the
// link's fragment (#AFK1-…), which never reaches a server; the page
// decodes it in the browser (raw deflate + base64url, as buildlab.Encode
// writes it) and shows it. WoW Forever and Retail talent builds are drawn
// by name from AFKed's own data files (/data/…, Blizzard credited). Not
// indexed: every build is someone's link.
func buildPage(c chrome) string {
	m := Meta{Route: "/build/", Title: "Shared build | AFKed", Desc: "A build shared from AFKed, shown read-only. AFKed no longer supports Build Lab.", NoIndex: true}
	main := fmt.Sprintf(`<main class="afk-g" %s>
<h1 %s id="bn">Shared build</h1>
<p %s id="bm">Opening the build in this link…</p>
<div id="bt"></div>
<div id="bl" style="margin:18px 0;color:#C9C9D6;font-size:15px;line-height:1.6"></div>
<p %s>A read-only view of a shared build. AFKed no longer supports Build Lab.</p>
<p %s><a href="/" style="color:#A78BFA;font-weight:600">Back to afked.ai</a></p>
<p id="bs" style="color:#8A8A9A;font-size:12px"></p>
</main>
<style>
.ft{display:flex;gap:10px;flex-wrap:wrap;margin:14px 0}.tr{flex:1 1 220px;background:#12121C;border:1px solid #26263A;border-radius:12px;padding:10px 12px}
.tr h3{margin:0 0 8px;font:600 15px Inter,system-ui,sans-serif;color:#F5F5FA}.g{display:grid;grid-template-columns:repeat(4,1fr);gap:6px}
.n{border:1px solid #33334A;border-radius:8px;padding:4px;min-height:38px;font-size:11px;line-height:1.25;color:#8A8A9A;background:#0E0E16}
.n.p{border-color:#22C55E;color:#E5FBEA}.n.m{border-color:#F59E0B;color:#FFF7D6;background:#2A1D06}.n b{display:block;font-size:10px;opacity:.8}
</style>
<script>
(function(){
var $=function(i){return document.getElementById(i)};
var games={"bnet-wow@forever":"WoW Forever","bnet-wow":"World of Warcraft","steam-1938090":"Call of Duty"};
function fail(t){$("bm").textContent=t}
function b64(s){s=s.replace(/-/g,"+").replace(/_/g,"/");while(s.length%%4)s+="=";var r=atob(s),a=new Uint8Array(r.length);for(var i=0;i<r.length;i++)a[i]=r.charCodeAt(i);return a}
function esc(s){return String(s).replace(/[&<>"]/g,function(c){return{"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]})}
var h=decodeURIComponent(location.hash.slice(1)),i=h.indexOf("AFK1-");
if(i<0){fail("This link has no build in it.");return}
if(!window.DecompressionStream){fail("This browser can't show build links. Try a current version of Chrome, Edge, Firefox or Safari.");return}
var code=h.slice(i+5).split(/[^A-Za-z0-9_-]/)[0];
new Response(new Blob([b64(code)]).stream().pipeThrough(new DecompressionStream("deflate-raw"))).text().then(function(t){
var p=JSON.parse(t),c=p.c||{};
$("bn").textContent=p.n||"Shared build";document.title=(p.n||"Shared build")+" | AFKed";
$("bm").textContent=(games[p.g]?games[p.g]+" · ":"")+"Shared from AFKed";
if(p.t==="wow-forever-talents")return forever(c);
if(p.t==="wow-retail")return names("/data/wow-talents.json",c,"Talent data: Blizzard Entertainment (World of Warcraft Game Data API). Not affiliated with or endorsed by Blizzard.");
var rows=[];for(var k in c){if(c[k])rows.push("<div><span style=\"color:#8A8A9A\">"+esc(k.replace(/^slot\./,"").replace(/^./,function(x){return x.toUpperCase()}))+"</span>: "+esc(String(c[k]).split("|")[0])+"</div>")}
$("bl").innerHTML=rows.join("");
}).catch(function(){fail("This link is damaged or incomplete. Ask for the link again.")});
function forever(c){
fetch("/data/wow-talents-forever.json").then(function(r){return r.json()}).then(function(d){
var cl=null;d.classes.forEach(function(x){if(String(x.id)===c["class"])cl=x});
if(!cl){$("bl").textContent="Class not found in the current talent data.";return}
var tot=0,html="<div class=\"ft\">";
cl.trees.forEach(function(t){
var lo=99,sp=0;t.nodes.forEach(function(id){var n=d.nodes[id];if(n.col<lo)lo=n.col;sp+=+(c["n."+id]||0)});tot+=sp;
html+="<div class=\"tr\"><h3>"+esc(t.name)+" "+sp+"</h3><div class=\"g\">";
var cells={};t.nodes.forEach(function(id){var n=d.nodes[id];cells[n.row+":"+(n.col-lo)]=n});
for(var r=1;r<=7;r++)for(var k=0;k<4;k++){var n=cells[r+":"+k];if(!n){html+="<div></div>";continue}
var rk=+(c["n."+n.id]||0),cls=rk>=n.max?"n m":rk>0?"n p":"n";
html+="<div class=\""+cls+"\" title=\""+esc((n.opts[0].desc||[])[Math.max(rk-1,0)]||"")+"\">"+esc(n.opts[0].name)+"<b>"+rk+"/"+n.max+"</b></div>"}
html+="</div></div>"});
$("bt").innerHTML="<p style=\"font-weight:600\">"+esc(cl.name)+" · "+tot+" of 51 points</p>"+html+"</div>";
$("bs").textContent="Talent data: Blizzard Entertainment (World of Warcraft Game Data API, WoW Forever). Not affiliated with or endorsed by Blizzard.";
}).catch(function(){$("bl").textContent="Talent data couldn't load. Reload the page to try again."})}
function names(url,c,credit){fetch(url).then(function(r){return r.json()}).then(function(d){
var out=[];for(var k in c){if(k.indexOf("n.")===0){var n=d.nodes[k.slice(2)];if(n&&n.opts&&n.opts.length){var o=+(c["c."+k.slice(2)]||0);out.push(esc((n.opts[o]||n.opts[0]).name)+" "+c[k]+"/"+n.max)}}}
$("bl").innerHTML=out.join(" · ");$("bs").textContent=credit}).catch(function(){})}
})();
</script>
`, sMain, sH1, sLead, sP, sP)
	return c.page(m, main)
}
