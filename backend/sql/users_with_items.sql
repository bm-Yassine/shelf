SELECT User.Name AS UserName,-- Gets all the users with all their items
       ItemKind.Name AS ItemName,
       KindTag.Name AS ItemKind,
       Item.Shelf AS Shelf
  FROM ItemKind
       JOIN
       Item ON Item.ItemKindId = ItemKind.ItemKindId
       JOIN
       User ON User.UserId = Item.OwnerId
       JOIN
       ItemKindTagRel ON ItemKindTagRel.ItemKindId = ItemKind.ItemKindId
       JOIN
       KindTag ON KindTag.KindTagId = ItemKindTagRel.KindTagId
 ORDER BY User.UserId,
          Item.Shelf;
